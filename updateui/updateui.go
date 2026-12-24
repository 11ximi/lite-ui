// Package updateui provides the unified instant-save Software Updates settings
// rows (automatic checks, automatic install, inline version check & download
// progress, action buttons, and error notice) shared across lite-* apps.
package updateui

import (
	"fmt"
	"strings"

	kiti18n "github.com/11ximi/lite-kit/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/components"
	"github.com/11ximi/lite-ui/icons"
	"github.com/11ximi/lite-ui/tokens"
)

var catalog = kiti18n.New(map[string]string{
	"Automatic checks":                                               "自动检查",
	"Checks signed stable releases from GitHub.":                     "自动检查 GitHub 签名稳定版更新。",
	"Check for updates automatically":                                "自动检查更新",
	"Automatic install":                                              "自动安装",
	"Installs signed updates and restarts; waits for running tasks.": "下载并安装签名更新后自动重启；任务进行时会等待完成。",
	"Download, install and restart automatically":                    "自动下载、安装并重启",
	"Version checks":                                                 "版本检查",
	"Current version":                                                "当前版本",
	"Check for updates":                                              "检查更新",
	"Checking for updates…":                                          "正在检查更新…",
	"You are up to date (current %s)":                                "已是最新版本（当前 %s）",
	"New version available":                                          "发现新版本",
	"Downloading…":                                                   "正在下载…",
	"Update download progress":                                       "更新下载进度",
	"A task is running; the update restarts when it finishes.":       "有任务正在执行，完成后将自动重启应用更新。",
	"Update installed; applies after restart.":                       "更新已安装，重启后生效。",
	"Restarting to apply the update…":                                "正在重启以应用更新…",
	"Open release page":                                              "打开发行页",
	"Download & install":                                             "下载并安装",
	"Restart & update":                                               "重启并更新",
	"Restart & update now":                                           "立即重启并更新",
	"Version %s couldn't start, so %s went back to %s.":              "版本 %s 启动失败，%s 已回退至 %s。",
})

// Kind describes the active lifecycle stage of an available update.
type Kind string

const (
	KindAvailable   Kind = ""
	KindDownloading Kind = "downloading"
	KindWaiting     Kind = "waiting"
	KindReady       Kind = "ready"
	KindInstalling  Kind = "installing"
)

// State holds the display snapshot rendered by Section.
type State struct {
	AppName        string
	CurrentVersion string
	Arch           string

	AutoCheck   bool
	AutoInstall bool

	Checking   bool
	UpToDate   bool
	Available  bool
	Version    string
	PageURL    string
	Kind       Kind
	Stage      string
	Error      string
	RolledBack string
}

// Config configures the shared Software Updates settings block.
type Config struct {
	Tokens tokens.Tokens
	Lang   string // "en", "zh", or "zh-CN"

	State State

	// Optional fine-grained download signals so progress ticks update without
	// rebuilding the surrounding settings page. Progress < 0 renders an
	// indeterminate ProgressBar and hides the percentage text.
	ProgressSig *ui.Signal[float64]
	StageSig    *ui.Signal[string]

	// Optional accessibility label overrides.
	AutoCheckLabel   string
	AutoInstallLabel string

	// Instant-save callbacks. Returning a non-nil error from OnAutoCheck or
	// OnAutoInstall reverts the switch to its previous state and invokes OnError.
	OnAutoCheck   func(enabled bool) error
	OnAutoInstall func(enabled bool) error
	OnError       func(err error)
	OnCheck       func()
	OnDownload    func()
	OnInstall     func(forceNow bool)
	OnOpenPage    func(url string)
}

// Section renders the complete Software Updates settings rows (Automatic checks,
// Automatic install, inline Version checks with live status/progress, contextual
// action row, and inline error notice).
func Section(cfg Config) {
	d := cfg.Tokens
	lang := normalizeLang(cfg.Lang)
	st := cfg.State
	t := func(key string) string { return catalog.Translate(lang, key) }

	autoCheckSig := ui.NewSignal(st.AutoCheck)
	autoInstallSig := ui.NewSignal(st.AutoInstall)

	autoCheckLabel := firstNonEmpty(cfg.AutoCheckLabel, t("Check for updates automatically"))
	autoInstallLabel := firstNonEmpty(cfg.AutoInstallLabel, t("Download, install and restart automatically"))

	renderSwitchRow(d, "updates-auto", t("Automatic checks"), t("Checks signed stable releases from GitHub."), autoCheckLabel, autoCheckSig, func() {
		next := autoCheckSig.Peek()
		if cfg.OnAutoCheck != nil {
			if err := cfg.OnAutoCheck(next); err != nil {
				autoCheckSig.Set(!next)
				if cfg.OnError != nil {
					cfg.OnError(err)
				}
			}
		}
	})
	components.InsetDivider(d)
	renderSwitchRow(d, "updates-auto-install", t("Automatic install"), t("Installs signed updates and restarts; waits for running tasks."), autoInstallLabel, autoInstallSig, func() {
		next := autoInstallSig.Peek()
		if cfg.OnAutoInstall != nil {
			if err := cfg.OnAutoInstall(next); err != nil {
				autoInstallSig.Set(!next)
				if cfg.OnError != nil {
					cfg.OnError(err)
				}
			}
		}
	})
	components.InsetDivider(d)

	// Inline Version checks row: version metadata on left, live status/progress in middle, check button on right.
	ui.Row().Key("update-check-row").Style(
		s.Width(s.Fill), s.Padding(11, 14), s.Gap(12), s.Align(s.Center), s.Wrap(true),
	).Children(func() {
		ui.Column().Style(s.MinWidth(140), s.Gap(2)).Children(func() {
			ui.Text(t("Version checks")).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
			meta := fmt.Sprintf("%s %s", t("Current version"), st.CurrentVersion)
			if st.Arch != "" {
				meta += " · " + st.Arch
			}
			ui.Text(meta).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
		})

		renderInlineStatus(d, cfg, t)

		components.ActionButton(d, components.ButtonGhost, "update-check", t("Check for updates"), "refresh").
			Disabled(st.Checking || (st.Available && (st.Kind == KindDownloading || st.Kind == KindInstalling))).
			OnClick(func() {
				if cfg.OnCheck != nil {
					cfg.OnCheck()
				}
			})
	})

	if st.Available && (st.Kind == KindAvailable || st.Kind == KindReady || st.Kind == KindWaiting) {
		components.InsetDivider(d)
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(11, 14), s.Gap(8), s.Align(s.Center), s.Justify(s.End), s.Wrap(true),
		).Children(func() {
			switch st.Kind {
			case KindAvailable:
				if cfg.OnOpenPage != nil && strings.TrimSpace(st.PageURL) != "" {
					components.ActionButton(d, components.ButtonGhost, "update-open-page", t("Open release page"), "globe").
						OnClick(func() { cfg.OnOpenPage(st.PageURL) })
				}
				components.ActionButton(d, components.ButtonPrimary, "update-download", t("Download & install"), "download").
					OnClick(func() {
						if cfg.OnDownload != nil {
							cfg.OnDownload()
						}
					})
			case KindReady:
				components.ActionButton(d, components.ButtonPrimary, "update-install", t("Restart & update"), "check").
					OnClick(func() {
						if cfg.OnInstall != nil {
							cfg.OnInstall(false)
						}
					})
			case KindWaiting:
				components.ActionButton(d, components.ButtonPrimary, "update-install-now", t("Restart & update now"), "check").
					OnClick(func() {
						if cfg.OnInstall != nil {
							cfg.OnInstall(true)
						}
					})
			}
		})
	}

	if st.Error != "" {
		ui.Box().Style(s.Padding(4, 10)).Children(func() {
			components.Notice(d, st.Error, true)
		})
	}
}

func renderInlineStatus(d tokens.Tokens, cfg Config, t func(string) string) {
	st := cfg.State
	if st.Available {
		switch st.Kind {
		case KindAvailable:
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
				if svg := icons.Get("download"); svg != nil {
					ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.TextColor(d.Accent), s.NoShrink(true))
				}
				ui.Text(t("New version available")+" "+st.Version).Style(
					s.FontSize(tokens.CaptionSize), s.TextColor(d.Accent), s.SingleLine(true),
				)
			})
			return

		case KindDownloading:
			fallbackStage := st.Stage
			if fallbackStage == "" {
				fallbackStage = t("Downloading…")
			}
			progSig := cfg.ProgressSig
			if progSig == nil {
				progSig = ui.NewSignal(-1.0)
			}
			stageText := func() string {
				if cfg.StageSig != nil {
					if v := cfg.StageSig.Get(); v != "" {
						return v
					}
				}
				return fallbackStage
			}
			ui.Column().Key("update-status").Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
					if svg := icons.Get("download"); svg != nil {
						ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.TextColor(d.Accent), s.NoShrink(true))
					}
					ui.Text(stageText).Tooltip(stageText).Style(
						s.FontSize(tokens.CaptionSize), s.TextColor(d.Text2),
						s.Grow(1), s.MinWidth(0), s.SingleLine(true),
					)
					ui.Text(func() string {
						p := progSig.Get()
						if p < 0 {
							return ""
						}
						return fmt.Sprintf("%d%%", int(p*100+0.5))
					}).Style(
						s.Font(tokens.DefaultMonoFont), s.FontSize(tokens.CaptionSize),
						s.FontFeatures("tnum"), s.TextColor(d.Text2), s.NoShrink(true),
					)
				})
				components.ProgressBar(d, "update-download-progress", t("Update download progress"), progSig, d.Accent)
			})
			return

		default:
			iconName, col := "load", d.Accent
			stageText := st.Stage
			switch st.Kind {
			case KindWaiting:
				iconName, col = "load", d.Warning
				if stageText == "" {
					stageText = t("A task is running; the update restarts when it finishes.")
				}
			case KindReady:
				iconName, col = "check", d.Success
				if stageText == "" {
					stageText = t("Update installed; applies after restart.")
				}
			case KindInstalling:
				if stageText == "" {
					stageText = t("Restarting to apply the update…")
				}
			}
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
				if svg := icons.Get(iconName); svg != nil {
					ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.TextColor(col), s.NoShrink(true))
				}
				ui.Text(stageText).Tooltip(stageText).Style(
					s.FontSize(tokens.CaptionSize), s.TextColor(d.Text2),
					s.Grow(1), s.MinWidth(0), s.SingleLine(true),
				)
			})
			return
		}
	}

	if st.Checking {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Spinner().Label(t("Checking for updates…")).Style(s.FontSize(tokens.CaptionSize), s.TextColor(d.Text3))
			ui.Text(t("Checking for updates…")).Style(s.FontSize(tokens.CaptionSize), s.TextColor(d.Text2), s.SingleLine(true))
		})
		return
	}

	if st.RolledBack != "" {
		msg := fmt.Sprintf(t("Version %s couldn't start, so %s went back to %s."), st.RolledBack, st.AppName, st.CurrentVersion)
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			if svg := icons.Get("alert"); svg != nil {
				ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.TextColor(d.Warning), s.NoShrink(true))
			}
			ui.Text(msg).Tooltip(msg).Style(s.FontSize(tokens.CaptionSize), s.TextColor(d.Text2), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
		return
	}

	if st.UpToDate && st.Error == "" {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			if svg := icons.Get("check"); svg != nil {
				ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.TextColor(d.Success), s.NoShrink(true))
			}
			ui.Textf(t("You are up to date (current %s)"), st.CurrentVersion).Style(
				s.FontSize(tokens.CaptionSize), s.TextColor(d.Text2), s.SingleLine(true),
			)
		})
		return
	}

	ui.Box().Style(s.Grow(1))
}

func renderSwitchRow(d tokens.Tokens, key, title, desc, switchLabel string, sig *ui.Signal[bool], onChange func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center), s.Wrap(true),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		ui.Switch(sig, "").Key(key).Label(switchLabel).Style(s.NoShrink(true)).OnChange(onChange)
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
