package setupui

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	kitsetup "github.com/11ximi/lite-kit/setup"
	"github.com/egoist/mygo/ui"
)

type fakeEngine struct {
	defaultDir     string
	installedDirs  map[string]bool
	autoStart      bool
	autoStartSil   bool
	installCalls   []kitsetup.Options
	uninstallCalls []kitsetup.Options
	handoffCalls   []kitsetup.Options
	launchCalls    []string
	installErr     error
	uninstallErr   error
	launchErr      error
}

func (f *fakeEngine) DefaultDir() string { return f.defaultDir }
func (f *fakeEngine) IsInstalled(dir string) bool {
	return f.installedDirs[filepath.Clean(dir)]
}
func (f *fakeEngine) ReadAutoStart() (bool, bool) { return f.autoStart, f.autoStartSil }
func (f *fakeEngine) Install(_ context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error {
	f.installCalls = append(f.installCalls, opts)
	if progress != nil {
		progress(kitsetup.Progress{Label: "app.exe", Done: 1, Total: 2, Fraction: 0.5})
		progress(kitsetup.Progress{Label: "done", Done: 2, Total: 2, Fraction: 1})
	}
	return f.installErr
}
func (f *fakeEngine) Uninstall(_ context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error {
	f.uninstallCalls = append(f.uninstallCalls, opts)
	if progress != nil {
		progress(kitsetup.Progress{Label: "done", Done: 1, Total: 1, Fraction: 1})
	}
	return f.uninstallErr
}
func (f *fakeEngine) HandOffUninstall(_ context.Context, opts kitsetup.Options) error {
	f.handoffCalls = append(f.handoffCalls, opts)
	return f.uninstallErr
}
func (f *fakeEngine) Launch(exe, dir string) error {
	f.launchCalls = append(f.launchCalls, exe+"|"+dir)
	return f.launchErr
}

func minAlphaIn(img *image.RGBA, x0, y0, x1, y1 int) uint8 {
	minA := uint8(255)
	b := img.Bounds()
	for y := max(b.Min.Y, y0); y < min(b.Max.Y, y1); y++ {
		for x := max(b.Min.X, x0); x < min(b.Max.X, x1); x++ {
			if a := img.RGBAAt(x, y).A; a < minA {
				minA = a
			}
		}
	}
	return minA
}

func TestInstallFlowRetrySilentToggleAndGlass(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "LiteWsl")
	eng := &fakeEngine{
		defaultDir: dir,
		installErr: &kitsetup.ErrProcessesRunning{
			Processes: []kitsetup.RunningProcess{{PID: 42, Path: `D:\LiteWsl\LiteWsl.exe`}},
		},
	}
	closed := false
	u := New(Config{
		AppName:             "Lite WSL",
		AppExeName:          "LiteWsl.exe",
		InstallDirName:      "LiteWsl",
		Version:             "0.5.1",
		FallbackIcon:        "terminal",
		Lang:                "en",
		SupportsSilentStart: true,
		Sync:                true,
		Options:             kitsetup.Options{Mode: kitsetup.ModeInstall, Source: "stage"},
		Engine:              eng,
		OnClose:             func() { closed = true },
	})

	tt := ui.NewTesterWith(u.View, DefaultWindowWidth, DefaultWindowHeight, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.SetVibrancy(true)
	tt.Frame()

	if got := minAlphaIn(tt.Image(), 40, 60, 560, 460); got >= 255 {
		t.Fatalf("expected translucent Arc glass with vibrancy, min alpha=%d", got)
	}
	if !tt.HasText("Install Lite WSL") || !tt.HasText("v0.5.1") {
		t.Fatalf("missing install header: %v", tt.Texts())
	}

	// Enable startup then enable silent start.
	startupSw, ok := tt.AccessByRole(ui.RoleSwitch, "Launch at startup")
	if !ok || startupSw.Checked {
		t.Fatalf("expected unchecked startup switch, ok=%v checked=%v", ok, startupSw.Checked)
	}
	tt.ClickAt(startupSw.Bounds.Center())
	tt.Frame()
	silentSw, ok := tt.AccessByRole(ui.RoleSwitch, "Start minimized")
	if !ok || silentSw.Disabled {
		t.Fatalf("expected enabled silent switch after enabling startup, ok=%v disabled=%v", ok, silentSw.Disabled)
	}
	tt.ClickAt(silentSw.Bounds.Center())
	tt.Frame()

	// Running-process conflict returns to ready stage and surfaces Retry.
	if err := tt.Click("Install"); err != nil {
		t.Fatalf("click Install: %v", err)
	}
	tt.Frame()
	if u.Stage() != StageReady || !strings.Contains(u.ErrorText(), "LiteWsl.exe") {
		t.Fatalf("expected running conflict, stage=%q err=%q", u.Stage(), u.ErrorText())
	}

	// Clear conflict and Retry.
	eng.installErr = nil
	if err := tt.Click("Retry"); err != nil {
		t.Fatalf("click Retry: %v", err)
	}
	tt.Frame()
	if u.Stage() != StageDone {
		t.Fatalf("expected StageDone, got %q (err=%q)", u.Stage(), u.ErrorText())
	}
	last := eng.installCalls[len(eng.installCalls)-1]
	if !last.AutoStart || !last.AutoStartSilent || !last.Desktop || !last.StartMenu {
		t.Fatalf("unexpected install options: %+v", last)
	}

	// Launch failure on Finish stays open with inline notice.
	eng.launchErr = errors.New("access denied")
	if err := tt.Click("Finish"); err != nil {
		t.Fatalf("click Finish: %v", err)
	}
	tt.Frame()
	if closed || !strings.Contains(u.ErrorText(), "access denied") {
		t.Fatalf("expected launch error kept visible, closed=%v err=%q", closed, u.ErrorText())
	}

	eng.launchErr = nil
	if err := tt.Click("Finish"); err != nil {
		t.Fatalf("click Finish retry: %v", err)
	}
	tt.Frame()
	if !closed || len(eng.launchCalls) != 2 {
		t.Fatalf("expected close after launch success: closed=%v launches=%v", closed, eng.launchCalls)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) > 0 || len(w) > 0 || len(s) > 0 {
		t.Fatalf("MyGo 1.0 diagnostics non-empty: untracked=%v ownedWrites=%v staticEffects=%v", u, w, s)
	}
}

func TestUpgradeDirectoryPickerAndLanguageToggle(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "Existing")
	fresh := filepath.Join(t.TempDir(), "Fresh")
	eng := &fakeEngine{
		defaultDir:    existing,
		installedDirs: map[string]bool{filepath.Clean(existing): true},
		autoStart:     true,
	}
	var pickerCB func(string, error)
	var langChanges []string
	u := New(Config{
		AppName:        "Lite Music",
		AppExeName:     "LiteMusic.exe",
		InstallDirName: "LiteMusic",
		Version:        "0.5.3",
		FallbackIcon:   "music",
		Lang:           "en",
		Sync:           true,
		Options:        kitsetup.Options{Mode: kitsetup.ModeInstall, Source: "payload"},
		Engine:         eng,
		ChooseDir: func(_ string, apply func(string, error)) {
			pickerCB = apply
		},
		OnLanguageChange: func(lang string) { langChanges = append(langChanges, lang) },
	})

	tt := ui.NewTesterWith(u.View, DefaultWindowWidth, DefaultWindowHeight, ui.TesterOptions{Dark: false})
	defer tt.Close()
	tt.Frame()

	if !u.IsUpgrade() || !tt.HasText("Upgrade Lite Music") {
		t.Fatalf("expected upgrade mode, texts=%v", tt.Texts())
	}
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Launch at startup")
	if !ok || !sw.Checked {
		t.Fatalf("upgrade should inherit existing autostart state, ok=%v checked=%v", ok, sw.Checked)
	}

	// Pick invalid relative dir -> rejected.
	if err := tt.Click("Change…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pickerCB("relative/dir", nil)
	tt.Frame()
	if !tt.HasText("Choose a valid install folder.") || u.TargetDir() != existing {
		t.Fatalf("invalid folder should be rejected: dir=%q err=%q", u.TargetDir(), u.ErrorText())
	}

	// Pick fresh parent dir -> appends InstallDirName and switches back to fresh install.
	if err := tt.Click("Change…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pickerCB(fresh, nil)
	tt.Frame()
	wantFresh := filepath.Join(fresh, "LiteMusic")
	if u.IsUpgrade() || u.TargetDir() != wantFresh || !tt.HasText("Install Lite Music") {
		t.Fatalf("fresh dir did not append app subdir or switch mode: upgrade=%v dir=%q want=%q", u.IsUpgrade(), u.TargetDir(), wantFresh)
	}

	// Pick dir already ending with InstallDirName -> does not double-append.
	if err := tt.Click("Change…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pickerCB(wantFresh, nil)
	tt.Frame()
	if u.TargetDir() != wantFresh {
		t.Fatalf("picking existing app subdir doubled folder: got %q want %q", u.TargetDir(), wantFresh)
	}

	// Pick existing custom installed dir -> keeps exact dir and switches back to upgrade.
	if err := tt.Click("Change…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	pickerCB(existing, nil)
	tt.Frame()
	if !u.IsUpgrade() || u.TargetDir() != existing {
		t.Fatalf("picking existing custom install dir failed: upgrade=%v dir=%q want=%q", u.IsUpgrade(), u.TargetDir(), existing)
	}

	// Drive root resolves to <root>/LiteMusic (plus Windows D:\ check on all platforms).
	if err := tt.Click("Change…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	root := string(filepath.Separator)
	if runtime.GOOS == "windows" {
		root = `D:\`
	}
	pickerCB(root, nil)
	tt.Frame()
	if u.TargetDir() != filepath.Join(root, "LiteMusic") {
		t.Fatalf("drive root not resolved: got %q", u.TargetDir())
	}
	if got, err := resolvePickedDir(`D:\`, "LiteWsl", nil); err != nil || got != `D:\LiteWsl` {
		t.Fatalf("resolvePickedDir(D:\\) = %q, %v", got, err)
	}
	if got, err := resolvePickedDir(`D:\Apps`, "LiteWsl", nil); err != nil || got != `D:\Apps\LiteWsl` {
		t.Fatalf("resolvePickedDir(D:\\Apps) = %q, %v", got, err)
	}
	if got, err := resolvePickedDir(`D:\Apps\LiteWsl`, "LiteWsl", nil); err != nil || got != `D:\Apps\LiteWsl` {
		t.Fatalf("resolvePickedDir(D:\\Apps\\LiteWsl) = %q, %v", got, err)
	}

	// Toggle language EN -> ZH -> EN.
	if err := tt.Click("中文"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("安装 Lite Music") || len(langChanges) != 1 || langChanges[0] != "zh-CN" {
		t.Fatalf("language toggle to zh failed: changes=%v texts=%v", langChanges, tt.Texts())
	}
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "%!(") {
			t.Fatalf("broken format placeholder in rendered zh text: %q", txt)
		}
	}
	if err := tt.Click("EN"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Install Lite Music") {
		t.Fatalf("language toggle back to en failed: texts=%v", tt.Texts())
	}
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "%!(") {
			t.Fatalf("broken format placeholder in rendered en text: %q", txt)
		}
	}
}

func TestUninstallDirectAndHandOffModes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "LiteMusic")

	// Direct uninstall shows StageDone.
	eng1 := &fakeEngine{defaultDir: dir}
	u1 := New(Config{
		AppName:        "Lite WSL",
		AppExeName:     "LiteWsl.exe",
		InstallDirName: "LiteWsl",
		Version:        "0.5.1",
		Lang:           "en",
		UserDataDir:    filepath.Join(t.TempDir(), "Lite WSL"),
		Sync:           true,
		Options:        kitsetup.Options{Mode: kitsetup.ModeUninstall, Dir: dir},
		Engine:         eng1,
	})
	tt1 := ui.NewTesterWith(u1.View, DefaultWindowWidth, DefaultWindowHeight, ui.TesterOptions{Dark: true})
	tt1.Frame()
	if err := tt1.Click("Uninstall"); err != nil {
		t.Fatal(err)
	}
	tt1.Frame()
	tt1.Close()
	if u1.Stage() != StageDone || len(eng1.uninstallCalls) != 1 {
		t.Fatalf("direct uninstall failed: stage=%q calls=%d", u1.Stage(), len(eng1.uninstallCalls))
	}

	// HandOff uninstall auto-closes and releases PreventClose.
	eng2 := &fakeEngine{defaultDir: dir}
	closed := false
	u2 := New(Config{
		AppName:             "Lite Music",
		AppExeName:          "LiteMusic.exe",
		InstallDirName:      "LiteMusic",
		Version:             "0.5.3",
		Lang:                "en",
		ShowRemoveData:      true,
		UseHandOffUninstall: true,
		Sync:                true,
		Options:             kitsetup.Options{Mode: kitsetup.ModeUninstall, Dir: dir},
		Engine:              eng2,
		OnClose:             func() { closed = true },
	})
	tt2 := ui.NewTesterWith(u2.View, DefaultWindowWidth, DefaultWindowHeight, ui.TesterOptions{Dark: false})
	tt2.Frame()
	sw, ok := tt2.AccessByRole(ui.RoleSwitch, "Also remove user settings and cache")
	if !ok || sw.Checked {
		t.Fatalf("remove-data switch should default off, ok=%v checked=%v", ok, sw.Checked)
	}
	tt2.ClickAt(sw.Bounds.Center())
	tt2.Frame()
	if err := tt2.Click("Uninstall"); err != nil {
		t.Fatal(err)
	}
	tt2.Frame()
	tt2.Close()
	if !closed || u2.PreventClose() || len(eng2.handoffCalls) != 1 || !eng2.handoffCalls[0].RemoveUserData {
		t.Fatalf("handoff uninstall failed: closed=%v preventClose=%v calls=%+v", closed, u2.PreventClose(), eng2.handoffCalls)
	}
}

func TestProgressUpdatesAvoidFullTreeRebuild(t *testing.T) {
	eng := &fakeEngine{defaultDir: filepath.Join(t.TempDir(), "LiteApp")}
	u := New(Config{
		AppName:        "Lite App",
		AppExeName:     "LiteApp.exe",
		InstallDirName: "LiteApp",
		Version:        "1.0.0",
		Lang:           "en",
		Sync:           true,
		Options:        kitsetup.Options{Mode: kitsetup.ModeInstall, Dir: eng.defaultDir},
		Engine:         eng,
	})
	u.stage = StageWorking
	w, h := u.PreferredWindowSize()
	tt := ui.NewTesterWith(u.View, float32(w), float32(h), ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Frame()

	revBefore := u.rev.Peek()
	u.reportProgress(kitsetup.Progress{Label: "a.bin", Fraction: 0.25}, "Writing application files…")
	u.reportProgress(kitsetup.Progress{Label: "a2.bin", Fraction: 0.251}, "Writing application files…") // throttled
	u.reportProgress(kitsetup.Progress{Label: "b.bin", Fraction: 0.75}, "Writing application files…")
	tt.Frame()

	if u.rev.Peek() != revBefore {
		t.Fatalf("reportProgress should not trigger full view rebuild: rev %d -> %d", revBefore, u.rev.Peek())
	}
	if got := u.progressSig.Peek(); got != 0.75 {
		t.Fatalf("expected progress 0.75, got %v", got)
	}
	if !tt.HasText("75%") {
		t.Fatalf("expected fine-grained percentage update to 75%%, texts=%v", tt.Texts())
	}
}

func TestExportPreviews(t *testing.T) {
	dir := os.Getenv("LITE_UI_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set LITE_UI_PREVIEW_DIR to export setupui preview screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	save := func(name string, tt *ui.Tester) {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name   string
		app    string
		ver    string
		icon   string
		silent bool
		mode   kitsetup.Mode
		dark   bool
		lang   string
	}{
		{"lite-wsl-install-dark-zh.png", "Lite WSL", "0.5.1", "terminal", true, kitsetup.ModeInstall, true, "zh-CN"},
		{"lite-music-install-dark-zh.png", "Lite Music", "0.5.3", "music", false, kitsetup.ModeInstall, true, "zh-CN"},
		{"lite-music-install-light-zh.png", "Lite Music", "0.5.3", "music", false, kitsetup.ModeInstall, false, "zh-CN"},
		{"lite-music-uninstall-dark-zh.png", "Lite Music", "0.5.3", "music", false, kitsetup.ModeUninstall, true, "zh-CN"},
	} {
		eng := &fakeEngine{defaultDir: `D:\` + strings.ReplaceAll(tc.app, " ", "")}
		u := New(Config{
			AppName:             tc.app,
			AppExeName:          strings.ReplaceAll(tc.app, " ", "") + ".exe",
			InstallDirName:      strings.ReplaceAll(tc.app, " ", ""),
			Version:             tc.ver,
			FallbackIcon:        tc.icon,
			SupportsSilentStart: tc.silent,
			ShowRemoveData:      true,
			Lang:                tc.lang,
			Options:             kitsetup.Options{Mode: tc.mode, Dir: eng.defaultDir},
			Engine:              eng,
			ChooseDir:           func(string, func(string, error)) {},
		})
		w, h := u.PreferredWindowSize()
		tt := ui.NewTesterWith(u.View, float32(w), float32(h), ui.TesterOptions{Dark: tc.dark})
		tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
		tt.Frame()
		save(tc.name, tt)
		tt.Close()
	}

	// Also export working & done states for visual inspection.
	eng := &fakeEngine{defaultDir: `D:\LiteMusic`}
	uWork := New(Config{
		AppName:        "Lite Music",
		AppExeName:     "LiteMusic.exe",
		InstallDirName: "LiteMusic",
		Version:        "0.6.0",
		FallbackIcon:   "music",
		Lang:           "zh-CN",
		Options:        kitsetup.Options{Mode: kitsetup.ModeInstall, Dir: eng.defaultDir},
		Engine:         eng,
	})
	uWork.stage = StageWorking
	uWork.progressSig.Set(0.62)
	uWork.stageSig.Set(tr("zh-CN", "Writing application files…"))
	wW, hW := uWork.PreferredWindowSize()
	ttW := ui.NewTesterWith(uWork.View, float32(wW), float32(hW), ui.TesterOptions{Dark: true})
	ttW.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	ttW.Frame()
	save("lite-music-working-dark-zh.png", ttW)
	ttW.Close()

	uDone := New(Config{
		AppName:        "Lite Music",
		AppExeName:     "LiteMusic.exe",
		InstallDirName: "LiteMusic",
		Version:        "0.6.0",
		FallbackIcon:   "music",
		Lang:           "zh-CN",
		Options:        kitsetup.Options{Mode: kitsetup.ModeInstall, Dir: eng.defaultDir},
		Engine:         eng,
	})
	uDone.stage = StageDone
	ttD := ui.NewTesterWith(uDone.View, float32(wW), float32(hW), ui.TesterOptions{Dark: true})
	ttD.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	ttD.Frame()
	save("lite-music-done-dark-zh.png", ttD)
	ttD.Close()
}
