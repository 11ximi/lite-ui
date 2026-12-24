// Package startupui provides the unified instant-save Windows startup and
// silent-start settings rows shared across lite-* desktop applications.
package startupui

import (
	"os"
	"strings"

	kiti18n "github.com/11ximi/lite-kit/i18n"
	kitplatform "github.com/11ximi/lite-kit/platform"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/components"
	"github.com/11ximi/lite-ui/tokens"
)

var catalog = kiti18n.New(map[string]string{
	"Launch at startup": "开机自动启动",
	"Start automatically when you sign in to Windows.": "登录 Windows 时自动启动。",
	"Start minimized": "静默启动",
	"Stay in the system tray without opening the main window.": "开机启动时仅驻留托盘，不弹出主窗口。",
})

// Config configures the shared instant-save startup settings block.
type Config struct {
	Tokens tokens.Tokens
	Lang   string // "en", "zh", or "zh-CN"

	// Optional copy/accessibility overrides (defaults come from built-in EN/ZH catalog).
	StartupTitle string
	StartupDesc  string
	StartupKey   string
	SilentTitle  string
	SilentDesc   string
	SilentKey    string

	// Current state getters. If Watch is provided, changes to its return value
	// synchronize the switches with external state updates.
	Enabled func() bool
	Silent  func() bool
	Watch   func() uint64

	// OnChange applies the new startup state immediately. Returning a non-nil
	// error reverts the switches to Enabled()/Silent() and triggers OnError.
	OnChange func(enabled, silent bool) error
	OnError  func(err error)
}

// RegistryApplier returns an instant-save OnChange handler backed by
// github.com/11ximi/lite-kit/platform Windows Run registry helpers.
func RegistryApplier(displayName string, executableFn func() (string, error)) func(enabled, silent bool) error {
	if executableFn == nil {
		executableFn = os.Executable
	}
	return func(enabled, silent bool) error {
		exe, err := executableFn()
		if err != nil {
			return err
		}
		if enabled && silent {
			return kitplatform.SetAutoStart(displayName, exe, true, kitplatform.DefaultSilentFlag)
		}
		return kitplatform.SetAutoStart(displayName, exe, enabled)
	}
}

// RegistryReader returns Enabled and Silent getters reading the Windows Run entry.
func RegistryReader(displayName string) (enabled func() bool, silent func() bool) {
	return func() bool {
			en, _ := kitplatform.ReadAutoStart(displayName, kitplatform.DefaultSilentFlag)
			return en
		}, func() bool {
			en, sil := kitplatform.ReadAutoStart(displayName, kitplatform.DefaultSilentFlag)
			return en && sil
		}
}

// Rows renders the two linked instant-save startup rows (Launch at startup +
// Start minimized) separated by an inset hairline divider.
func Rows(cfg Config) {
	d := cfg.Tokens
	lang := normalizeLang(cfg.Lang)

	startupTitle := firstNonEmpty(cfg.StartupTitle, catalog.Translate(lang, "Launch at startup"))
	startupDesc := firstNonEmpty(cfg.StartupDesc, catalog.Translate(lang, "Start automatically when you sign in to Windows."))
	startupKey := firstNonEmpty(cfg.StartupKey, "launch-at-startup")

	silentTitle := firstNonEmpty(cfg.SilentTitle, catalog.Translate(lang, "Start minimized"))
	silentDesc := firstNonEmpty(cfg.SilentDesc, catalog.Translate(lang, "Stay in the system tray without opening the main window."))
	silentKey := firstNonEmpty(cfg.SilentKey, "start-minimized")

	readEnabled := func() bool {
		if cfg.Enabled != nil {
			return cfg.Enabled()
		}
		return false
	}
	readSilent := func() bool {
		if !readEnabled() {
			return false
		}
		if cfg.Silent != nil {
			return cfg.Silent()
		}
		return false
	}

	enabledSig := ui.NewSignal(readEnabled())
	silentSig := ui.NewSignal(readSilent())

	syncFromHost := func() {
		en := readEnabled()
		sil := readSilent()
		if enabledSig.Peek() != en {
			enabledSig.Set(en)
		}
		if silentSig.Peek() != sil {
			silentSig.Set(sil)
		}
	}

	if cfg.Watch != nil {
		ui.Watch(cfg.Watch, func(uint64, uint64) { syncFromHost() })
	}

	apply := func(nextEnabled, nextSilent bool) {
		if !nextEnabled {
			nextSilent = false
		}
		if cfg.OnChange != nil {
			if err := cfg.OnChange(nextEnabled, nextSilent); err != nil {
				syncFromHost()
				if cfg.OnError != nil {
					cfg.OnError(err)
				}
				return
			}
		}
		enabledSig.Set(nextEnabled)
		silentSig.Set(nextSilent)
	}

	renderRow(d, startupKey, startupTitle, startupDesc, enabledSig, nil, func() {
		on := enabledSig.Peek()
		apply(on, on && silentSig.Peek())
	})
	components.InsetDivider(d)
	silentDisabled := func() bool { return !enabledSig.Get() }
	renderRow(d, silentKey, silentTitle, silentDesc, silentSig, silentDisabled, func() {
		if !enabledSig.Peek() {
			silentSig.Set(false)
			return
		}
		apply(true, silentSig.Peek())
	})
}

func renderRow(d tokens.Tokens, key, title, desc string, sig *ui.Signal[bool], disabled func() bool, onChange func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center), s.Wrap(true),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		sw := ui.Switch(sig, "").Key(key).Label(title).Style(s.NoShrink(true))
		if disabled != nil {
			sw.Disabled(disabled).AccessDisabled(disabled)
		}
		sw.OnChange(onChange)
	})
}

func normalizeLang(lang string) string {
	norm := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(lang, "_", "-")))
	if norm == "zh" || norm == "zh-cn" || norm == "zh-hans" {
		return kiti18n.Chinese
	}
	return kiti18n.English
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
