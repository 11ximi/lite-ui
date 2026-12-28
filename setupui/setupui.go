// Package setupui implements the unified Arc-styled native installer and
// uninstaller window shared across lite-* desktop applications.
package setupui

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"strings"
	"sync"

	kitsetup "github.com/11ximi/lite-kit/setup"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/icons"
	"github.com/11ximi/lite-ui/tokens"
)

const (
	DefaultWindowWidth  = 520
	DefaultWindowHeight = 450
	MinWindowWidth      = 480
	MinWindowHeight     = 320

	setupFieldHeight  float32 = 36
	setupFieldRadius  float32 = 10
	setupButtonHeight float32 = 34
	setupButtonRadius float32 = 10
	setupCardRadius   float32 = 14
)

// Stage describes the current lifecycle stage of the setup window.
type Stage string

const (
	StageReady   Stage = "ready"
	StageWorking Stage = "working"
	StageDone    Stage = "done"
)

// Config parameterizes the unified setup window for a specific lite-* application.
type Config struct {
	// App identity.
	AppName        string // e.g. "Lite Music" or "Lite WSL"
	AppExeName     string // e.g. "LiteMusic.exe" or "LiteWsl.exe"
	InstallDirName string // e.g. "LiteMusic" or "LiteWsl" (used to resolve drive roots like D:\)
	Version        string // e.g. "0.5.3" (leading "v" is trimmed automatically)
	FallbackIcon   string // builtin icon name used when BrandIcon is nil (e.g. "install", "terminal")
	BrandIcon      func(size float32) ui.Element
	WindowIcon     []byte // optional window icon bytes for RunWindow

	// Appearance & language.
	Appearance string // "system" (default), "light", or "dark"
	AccentHex  string // optional custom #rrggbb accent color
	UIFont     string // optional UI font stack override
	Lang       string // "en", "zh", or "zh-CN" (defaults to "zh-CN")

	// Behavior & capabilities.
	Options             kitsetup.Options
	Engine              Engine
	UserDataDir         string // optional display path for remove-data option
	ShowRemoveData      bool   // force showing the remove-data toggle even if UserDataDir is empty
	SupportsSilentStart bool   // show the "Start minimized" toggle linked to "Launch at startup"
	UseHandOffUninstall bool   // call Engine.HandOffUninstall and auto-close instead of direct Uninstall
	Sync                bool   // execute install/uninstall synchronously (for deterministic unit tests)

	// Optional localized copy overrides.
	UpgradeSubtitle    LocalizedText
	UninstallSubtitle  LocalizedText
	RemoveDataTitle    LocalizedText
	RemoveDataSubtitle LocalizedText
	FooterHint         LocalizedText

	// Runtime hooks (wired automatically by RunWindow; injectable in tests).
	SystemDark       func() bool
	Dispatch         func(func())
	ChooseDir        func(current string, apply func(string, error))
	OnClose          func()
	OnLanguageChange func(lang string)
	FormatError      func(err error, lang string) string
}

// PreferredWindowSize computes a balanced window size tailored to the active
// mode and option count so there are no awkward empty gaps.
func (c Config) PreferredWindowSize() (width, height int) {
	width = DefaultWindowWidth
	if c.Options.Mode == kitsetup.ModeUninstall {
		if c.ShowRemoveData || strings.TrimSpace(c.UserDataDir) != "" {
			return width, 356
		}
		return width, 286
	}
	if c.SupportsSilentStart {
		return width, 506
	}
	return width, 450
}

// UI holds the interactive state and view for the unified setup window.
type UI struct {
	cfg Config

	mu          sync.Mutex
	lang        string
	targetDir   string
	upgrade     bool
	stage       Stage
	statusKey   string
	errText     string
	progressVal float64
	closed      bool

	ctx          *ui.Context
	rev          *ui.Signal[uint64]
	progressSig  *ui.Signal[float64]
	stageSig     *ui.Signal[string]
	targetDirSig *ui.Signal[string]
	desktopSig   *ui.Signal[bool]
	startMenuSig *ui.Signal[bool]
	startupSig   *ui.Signal[bool]
	silentSig    *ui.Signal[bool]
	launchSig    *ui.Signal[bool]
	removeSig    *ui.Signal[bool]
}

// New creates a unified setup UI from cfg.
func New(cfg Config) *UI {
	cfg.Version = strings.TrimPrefix(strings.TrimSpace(cfg.Version), "v")
	if cfg.Version == "" {
		cfg.Version = "0.0.0"
	}
	if cfg.Options.Mode == kitsetup.ModeNone {
		cfg.Options.Mode = kitsetup.ModeInstall
	}
	if cfg.FallbackIcon == "" {
		cfg.FallbackIcon = "install"
	}
	targetDir := strings.TrimSpace(cfg.Options.Dir)
	if targetDir == "" && cfg.Engine != nil {
		targetDir = cfg.Engine.DefaultDir()
	}
	upgrade := false
	if cfg.Options.Mode == kitsetup.ModeInstall && cfg.Engine != nil && targetDir != "" {
		upgrade = cfg.Engine.IsInstalled(targetDir)
	}

	desktop := true
	if cfg.Options.DesktopSet {
		desktop = cfg.Options.Desktop
	}
	startMenu := true
	if cfg.Options.StartMenuSet {
		startMenu = cfg.Options.StartMenu
	}
	var startup, silent bool
	if cfg.Options.Mode == kitsetup.ModeInstall {
		if cfg.Engine != nil && upgrade {
			startup, silent = cfg.Engine.ReadAutoStart()
		}
		if cfg.Options.AutoStartSet {
			startup = cfg.Options.AutoStart
		}
		if cfg.Options.AutoStartSilentSet {
			silent = cfg.Options.AutoStartSilent
		}
		if !cfg.SupportsSilentStart || !startup {
			silent = false
		}
	}

	u := &UI{
		cfg:          cfg,
		lang:         normalizeLang(cfg.Lang),
		targetDir:    targetDir,
		upgrade:      upgrade,
		stage:        StageReady,
		rev:          ui.NewSignal(uint64(0)),
		progressSig:  ui.NewSignal(float64(0)),
		stageSig:     ui.NewSignal(""),
		targetDirSig: ui.NewSignal(targetDir),
		desktopSig:   ui.NewSignal(desktop),
		startMenuSig: ui.NewSignal(startMenu),
		startupSig:   ui.NewSignal(startup),
		silentSig:    ui.NewSignal(silent),
		launchSig:    ui.NewSignal(true),
		removeSig:    ui.NewSignal(cfg.Options.RemoveUserData),
	}
	return u
}

// PreferredWindowSize returns the tailored window dimensions for this setup UI.
func (u *UI) PreferredWindowSize() (int, int) {
	return u.cfg.PreferredWindowSize()
}

// Stage returns the current setup stage.
func (u *UI) Stage() Stage {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.stage
}

// ErrorText returns the current inline error message, if any.
func (u *UI) ErrorText() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.errText
}

// TargetDir returns the current install/uninstall directory.
func (u *UI) TargetDir() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.targetDir
}

// IsUpgrade reports whether the current target directory already has an installation.
func (u *UI) IsUpgrade() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.upgrade
}

// Language returns the active UI language code ("en" or "zh-CN").
func (u *UI) Language() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.lang
}

// PreventClose reports whether closing the window should be blocked because an
// install/uninstall operation is actively running.
func (u *UI) PreventClose() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.stage == StageWorking && !u.closed
}

// SetDispatch updates the UI-thread dispatch callback (typically wired to win.Update).
func (u *UI) SetDispatch(fn func(func())) {
	u.mu.Lock()
	u.cfg.Dispatch = fn
	u.mu.Unlock()
}

// SetChooseDir updates the folder picker callback and refreshes the view if mounted.
func (u *UI) SetChooseDir(fn func(current string, apply func(string, error))) {
	u.mu.Lock()
	u.cfg.ChooseDir = fn
	mounted := u.ctx != nil
	u.mu.Unlock()
	if mounted {
		u.bump()
	}
}

// SetOnClose updates the window close callback.
func (u *UI) SetOnClose(fn func()) {
	u.mu.Lock()
	u.cfg.OnClose = fn
	u.mu.Unlock()
}

func (u *UI) t(key string, args ...any) string {
	return tr(u.Language(), key, args...)
}

func (u *UI) dispatch(fn func()) {
	u.mu.Lock()
	d := u.cfg.Dispatch
	ctx := u.ctx
	u.mu.Unlock()
	if d != nil {
		d(fn)
		return
	}
	if ctx != nil && !u.cfg.Sync {
		ctx.Post(fn)
		return
	}
	fn()
}

func (u *UI) syncProgress() {
	u.dispatch(func() {
		u.mu.Lock()
		p, sk, lang := u.progressVal, u.statusKey, u.lang
		u.mu.Unlock()
		u.progressSig.Set(p)
		if sk != "" {
			u.stageSig.Set(tr(lang, sk))
		} else {
			u.stageSig.Set("")
		}
	})
}

func (u *UI) bump() {
	u.dispatch(func() {
		u.mu.Lock()
		p, sk, lang := u.progressVal, u.statusKey, u.lang
		u.mu.Unlock()
		u.progressSig.Set(p)
		if sk != "" {
			u.stageSig.Set(tr(lang, sk))
		} else {
			u.stageSig.Set("")
		}
		u.rev.Update(func(v uint64) uint64 { return v + 1 })
	})
}

func (u *UI) closeWindow() {
	u.mu.Lock()
	if u.closed {
		u.mu.Unlock()
		return
	}
	u.closed = true
	if u.stage == StageWorking {
		// Release close guard before invoking OnClose so window OnClose allows exit.
		u.stage = StageDone
	}
	onClose := u.cfg.OnClose
	u.mu.Unlock()
	if onClose != nil {
		onClose()
	}
}

func (u *UI) formatError(err error) string {
	lang := u.Language()
	if u.cfg.FormatError != nil {
		if msg := u.cfg.FormatError(err, lang); msg != "" {
			return msg
		}
	}
	var running *kitsetup.ErrProcessesRunning
	switch {
	case errors.As(err, &running):
		name := u.cfg.AppName
		if len(running.Processes) > 0 && running.Processes[0].Path != "" {
			name = filepath.Base(running.Processes[0].Path)
		}
		return tr(lang, "%s is currently running. Close it and try again.", name)
	case errors.Is(err, kitsetup.ErrInvalidDir):
		return tr(lang, "Choose a valid install folder.")
	case errors.Is(err, kitsetup.ErrNotInstalled):
		return tr(lang, "%s isn't installed in this folder.", u.cfg.AppName)
	default:
		return err.Error()
	}
}

func (u *UI) refreshUpgradeLocked(dir string) {
	if u.cfg.Options.Mode != kitsetup.ModeInstall || u.cfg.Engine == nil {
		u.upgrade = false
		return
	}
	u.upgrade = dir != "" && u.cfg.Engine.IsInstalled(dir)
}

// resolvePickedDir normalizes a directory selected from the OS folder picker.
// When the user picks a drive root (e.g. D:\) or a parent directory (e.g. D:\Apps)
// that neither already ends with installDirName nor holds an existing installation,
// installDirName is appended automatically so loose files are never dumped into a
// shared folder.
func resolvePickedDir(picked, installDirName string, isInstalled func(string) bool) (string, error) {
	clean, err := kitsetup.ResolveInstallDir(picked, installDirName)
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(installDirName)
	if name == "" {
		return clean, nil
	}
	if strings.EqualFold(lastPathSegment(clean), name) {
		return clean, nil
	}
	if isInstalled != nil && isInstalled(clean) {
		return clean, nil
	}
	if len(clean) >= 2 && clean[1] == ':' {
		return strings.TrimRight(clean, `\`) + `\` + name, nil
	}
	return filepath.Join(clean, name), nil
}

func lastPathSegment(p string) string {
	trimmed := strings.TrimRight(p, `\/`)
	if i := strings.LastIndexAny(trimmed, `\/`); i >= 0 {
		return trimmed[i+1:]
	}
	return trimmed
}

func (u *UI) chooseDir() {
	u.mu.Lock()
	if u.stage == StageWorking {
		u.mu.Unlock()
		return
	}
	picker := u.cfg.ChooseDir
	u.mu.Unlock()
	if picker == nil {
		return
	}
	current := strings.TrimSpace(u.targetDirSig.Peek())
	picker(current, func(picked string, err error) {
		if err != nil {
			u.mu.Lock()
			u.errText = tr(u.lang, "Couldn't open the folder picker.")
			u.mu.Unlock()
			u.bump()
			return
		}
		picked = strings.TrimSpace(picked)
		if picked == "" {
			return
		}
		var checkInstalled func(string) bool
		if u.cfg.Options.Mode == kitsetup.ModeInstall && u.cfg.Engine != nil {
			checkInstalled = u.cfg.Engine.IsInstalled
		}
		clean, err := resolvePickedDir(picked, u.cfg.InstallDirName, checkInstalled)
		if err != nil {
			u.mu.Lock()
			u.errText = tr(u.lang, "Choose a valid install folder.")
			u.mu.Unlock()
			u.bump()
			return
		}
		u.mu.Lock()
		u.targetDir = clean
		u.errText = ""
		u.refreshUpgradeLocked(clean)
		u.mu.Unlock()
		u.targetDirSig.Set(clean)
		u.bump()
	})
}

func (u *UI) toggleLanguage() {
	u.mu.Lock()
	if u.stage == StageWorking {
		u.mu.Unlock()
		return
	}
	if isChinese(u.lang) {
		u.lang = "en"
	} else {
		u.lang = "zh-CN"
	}
	next := u.lang
	cb := u.cfg.OnLanguageChange
	u.mu.Unlock()
	if cb != nil {
		cb(next)
	}
	u.bump()
}

func (u *UI) runWork() {
	rawDir := strings.TrimSpace(u.targetDirSig.Peek())
	desktop := u.desktopSig.Peek()
	startMenu := u.startMenuSig.Peek()
	startup := u.startupSig.Peek()
	silent := u.cfg.SupportsSilentStart && startup && u.silentSig.Peek()
	removeData := u.removeSig.Peek()

	var cleanDir string
	var dirErr error
	if u.cfg.Options.Mode == kitsetup.ModeUninstall {
		cleanDir, dirErr = kitsetup.ValidateInstallDir(rawDir)
	} else {
		cleanDir, dirErr = kitsetup.ResolveInstallDir(rawDir, u.cfg.InstallDirName)
	}
	if dirErr != nil {
		u.mu.Lock()
		u.errText = tr(u.lang, "Choose a valid install folder.")
		u.mu.Unlock()
		u.bump()
		return
	}

	u.mu.Lock()
	if u.stage == StageWorking {
		u.mu.Unlock()
		return
	}
	u.targetDir = cleanDir
	u.refreshUpgradeLocked(cleanDir)
	u.stage = StageWorking
	u.errText = ""
	if u.cfg.Options.Mode == kitsetup.ModeUninstall && u.cfg.UseHandOffUninstall {
		u.progressVal = -1
		u.statusKey = "Removing application files…"
	} else {
		u.progressVal = 0.08
		u.statusKey = "Checking running processes…"
	}
	u.mu.Unlock()
	u.targetDirSig.Set(cleanDir)
	u.bump()

	exec := func() {
		if u.cfg.Engine == nil {
			u.finishWork(errors.New("setup engine is not configured"), false)
			return
		}
		if u.cfg.Options.Mode == kitsetup.ModeUninstall {
			opts := kitsetup.Options{
				Mode:           kitsetup.ModeUninstall,
				Dir:            cleanDir,
				Silent:         u.cfg.Options.Silent,
				RemoveUserData: removeData,
			}
			if u.cfg.UseHandOffUninstall {
				err := u.cfg.Engine.HandOffUninstall(context.Background(), opts)
				u.finishWork(err, err == nil)
				return
			}
			err := u.cfg.Engine.Uninstall(context.Background(), opts, func(p kitsetup.Progress) {
				u.reportProgress(p, "Removing application files…")
			})
			u.finishWork(err, false)
			return
		}

		opts := kitsetup.Options{
			Mode:               kitsetup.ModeInstall,
			Source:             u.cfg.Options.Source,
			Dir:                cleanDir,
			Desktop:            desktop,
			DesktopSet:         true,
			StartMenu:          startMenu,
			StartMenuSet:       true,
			AutoStart:          startup,
			AutoStartSet:       true,
			AutoStartSilent:    silent,
			AutoStartSilentSet: u.cfg.SupportsSilentStart,
		}
		err := u.cfg.Engine.Install(context.Background(), opts, func(p kitsetup.Progress) {
			u.reportProgress(p, "Writing application files…")
		})
		u.finishWork(err, false)
	}

	if u.cfg.Sync {
		exec()
		return
	}
	go exec()
}

func (u *UI) reportProgress(p kitsetup.Progress, workingKey string) {
	frac := p.Fraction
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	key := workingKey
	if p.Label == "done" {
		key = "Done"
		frac = 1
	}
	u.mu.Lock()
	if key == u.statusKey && math.Abs(frac-u.progressVal) < 0.005 {
		u.mu.Unlock()
		return
	}
	u.statusKey = key
	u.progressVal = frac
	u.mu.Unlock()
	// Update progress/stage signals directly without triggering a full view rebuild.
	u.syncProgress()
}

func (u *UI) finishWork(err error, closeOnSuccess bool) {
	if err != nil {
		msg := u.formatError(err)
		u.mu.Lock()
		u.stage = StageReady
		u.errText = msg
		u.mu.Unlock()
		u.bump()
		return
	}
	if closeOnSuccess {
		u.dispatch(func() { u.closeWindow() })
		return
	}
	u.mu.Lock()
	u.stage = StageDone
	u.progressVal = 1
	u.statusKey = "Done"
	u.errText = ""
	u.mu.Unlock()
	u.bump()
}

func (u *UI) finishAndClose() {
	if u.cfg.Options.Mode != kitsetup.ModeInstall || u.Stage() != StageDone || !u.launchSig.Peek() {
		u.closeWindow()
		return
	}
	dir := u.TargetDir()
	exe := filepath.Join(dir, u.cfg.AppExeName)
	exec := func() {
		if u.cfg.Engine == nil {
			u.dispatch(func() { u.closeWindow() })
			return
		}
		err := u.cfg.Engine.Launch(exe, dir)
		u.dispatch(func() {
			if err != nil {
				u.mu.Lock()
				u.errText = tr(u.lang, "Couldn't launch %s: %s", u.cfg.AppName, err)
				u.mu.Unlock()
				u.bump()
				return
			}
			u.closeWindow()
		})
	}
	if u.cfg.Sync {
		exec()
		return
	}
	go exec()
}

func (u *UI) resolveTokens(sysDark bool) tokens.Tokens {
	mode := u.cfg.Appearance
	if mode == "" {
		mode = "system"
	}
	return tokens.ForMode(mode, sysDark, u.cfg.AccentHex)
}

func (u *UI) versionLabel() string {
	v := strings.TrimSpace(u.cfg.Version)
	if v == "" || strings.EqualFold(v, "dev") {
		return v
	}
	return "v" + strings.TrimPrefix(v, "v")
}

// BrandBitmapIcon decodes pngBytes once and returns a BrandIcon callback suitable for Config.
func BrandBitmapIcon(pngBytes []byte, fallbackIcon string) func(size float32) ui.Element {
	var once sync.Once
	var bmp *ui.Bitmap
	return func(size float32) ui.Element {
		once.Do(func() {
			if len(pngBytes) > 0 {
				if decoded, err := ui.DecodeBitmapScaled(pngBytes, 256); err == nil {
					bmp = decoded
				}
			}
		})
		if bmp != nil {
			radius := size * 0.24
			if size <= 20 {
				radius = 4
			}
			return ui.Image(bmp).Fit(ui.Cover).Style(
				s.Width(size), s.Height(size), s.Radius(radius), s.Overflow(s.Clip), s.NoShrink(true),
			)
		}
		if svg := icons.Get(fallbackIcon); svg != nil {
			return ui.Icon(svg).Style(s.FontSize(size*0.65), s.NoShrink(true))
		}
		return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true))
	}
}
