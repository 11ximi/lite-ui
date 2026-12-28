package setupui

import (
	"fmt"

	kitsetup "github.com/11ximi/lite-kit/setup"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/components"
	"github.com/11ximi/lite-ui/tokens"
)

// View mounts the unified single-surface native installer/uninstaller window content.
func (u *UI) View() {
	c := ui.Current()
	u.mu.Lock()
	u.ctx = c
	u.mu.Unlock()

	ui.Shortcut(0, ui.KeyEscape, func() {
		if !u.PreventClose() {
			u.closeWindow()
		}
	})

	type renderKey struct {
		rev          uint64
		dark         bool
		vib          bool
		reduceMotion bool
		textScale    float32
	}

	ui.DynamicOn(func() renderKey {
		prefs := c.Preferences()
		sysDark := c.Theme().Dark
		if u.cfg.SystemDark != nil {
			sysDark = u.cfg.SystemDark()
		}
		return renderKey{
			rev:          u.rev.Get(),
			dark:         sysDark,
			vib:          c.Vibrancy().Get(),
			reduceMotion: prefs.ReduceMotion,
			textScale:    prefs.TextScale,
		}
	}, func(k renderKey) {
		d := u.resolveTokens(k.dark)
		tokens.ApplyTheme(c, d, u.cfg.UIFont)

		canvasBg := d.Canvas
		if k.vib {
			c.Root().Style(s.Background(s.Transparent))
			canvasBg = tokens.WorkspacePaneBgFor(d, true)
		}

		ui.Column().Key("setup-root").Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(canvasBg),
		).Children(func() {
			u.viewDragBar(c)
			bodyAttrs := []s.Attr{
				s.Grow(1), s.Width(s.Fill), s.MinHeight(0),
				s.Padding(2, 24, 18, 24), s.Gap(16),
			}
			if u.Stage() == StageReady {
				bodyAttrs = append(bodyAttrs, s.Overflow(s.Scroll))
			}
			ui.Column().Key("setup-body").Style(bodyAttrs...).Children(func() {
				u.viewBody(d, k.vib)
			})
			u.viewFooter(d, k.vib)
		})
	})
}

// viewDragBar renders a clean, quiet hidden-titlebar drag strip without repeating
// the app icon, name, or version right above the hero header.
func (u *UI) viewDragBar(c *ui.Context) {
	bar := c.TitleBar()
	size := c.Size()
	layout := func() components.TitleBarMetrics {
		return components.TitleBarLayout(size.Get().Width, bar.Get())
	}
	ui.Row().Key("setup-titlebar").Style(
		s.NoShrink(true), s.Width(s.Fill), s.Align(s.Center),
		s.Height(func() s.Length { return s.Px(layout().Height) }),
		s.Padding(func() s.Edges {
			l := layout()
			return s.Pad(0, l.RightPadding, 0, l.LeftPadding)
		}),
	).Children(func() {
		ui.Box().Key("setup-titlebar-drag").Style(s.Grow(1), s.Height(s.Fill)).
			Role(ui.RoleGroup).Label(u.t("Application title bar drag area")).DragWindow()
	})
}

func (u *UI) surfaceBg(d tokens.Tokens, vib bool) s.Color {
	if !vib {
		return d.Surface
	}
	if d.Dark {
		return s.RGBA(d.Surface.R, d.Surface.G, d.Surface.B, 0.72)
	}
	return s.RGBA(d.Surface.R, d.Surface.G, d.Surface.B, 0.82)
}

func (u *UI) fieldBg(d tokens.Tokens, vib bool) s.Color {
	if d.Dark {
		if vib {
			return s.RGBA(d.FieldBg.R, d.FieldBg.G, d.FieldBg.B, 0.70)
		}
		return d.FieldBg
	}
	if vib {
		return s.RGBA(d.Surface.R, d.Surface.G, d.Surface.B, 0.86)
	}
	return d.Surface
}

func (u *UI) heroBrandBadge(d tokens.Tokens) {
	const size float32 = 52
	if u.cfg.BrandIcon != nil {
		ui.Box().Style(
			s.Width(size), s.Height(size), s.Radius(14), s.Overflow(s.Clip), s.NoShrink(true),
			s.BorderWidth(1), s.BorderColor(d.Line1),
			s.Shadow(s.BoxShadow{X: 0, Y: 3, Blur: 10, Spread: -2, Color: d.CardShadow}),
		).Children(func() {
			u.cfg.BrandIcon(size)
		})
		return
	}
	components.IconBadge(d, u.cfg.FallbackIcon, d.Accent, size)
}

func (u *UI) setupHero(d tokens.Tokens, badge func(), title, versionPill, subtitle string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		if badge != nil {
			badge()
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(title).Role(ui.RoleHeading).Level(1).Style(
					s.FontSize(21), s.FontWeight(650), s.TextColor(d.Text), s.SingleLine(true),
				)
				if versionPill != "" {
					components.Badge(versionPill, d.Text3, d.SubtleFill)
				}
			})
			if subtitle != "" {
				ui.Text(subtitle).Style(
					s.FontSize(12.5), s.TextColor(d.Text3), s.LineHeight(1.4),
				)
			}
		})
	})
}

func (u *UI) optionGroup(d tokens.Tokens, vib bool, key string, rows func()) ui.Element {
	attrs := []s.Attr{
		s.Width(s.Fill), s.NoShrink(true),
		s.Radius(setupCardRadius), s.Overflow(s.Clip),
		s.Background(u.surfaceBg(d, vib)), s.BorderWidth(1), s.BorderColor(d.Line1),
	}
	if !d.Dark {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Color: d.CardShadow}))
	}
	card := ui.Column().Style(attrs...)
	if key != "" {
		card.Key(key)
	}
	return card.Children(rows)
}

func (u *UI) optionRow(d tokens.Tokens, key, title, desc string, sig *ui.Signal[bool]) ui.Element {
	var sw ui.Element
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(10, 14), s.Gap(14), s.Align(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(tokens.BodySize), s.FontWeight(500), s.TextColor(d.Text), s.SingleLine(true),
			)
			if desc != "" {
				ui.Text(desc).Style(
					s.FontSize(11.5), s.TextColor(d.Text3), s.LineHeight(1.35),
				)
			}
		})
		sw = ui.Switch(sig, "").Key(key).Label(title).Style(s.NoShrink(true))
	})
	return sw
}

func (u *UI) viewBody(d tokens.Tokens, vib bool) {
	stage := u.Stage()
	errText := u.ErrorText()
	isUpgrade := u.IsUpgrade()

	switch stage {
	case StageWorking:
		u.viewWorkingBody(d, isUpgrade)
	case StageDone:
		u.viewDoneBody(d, vib, isUpgrade, errText)
	default:
		if u.cfg.Options.Mode == kitsetup.ModeUninstall {
			u.viewUninstallReady(d, vib, errText)
		} else {
			u.viewInstallReady(d, vib, isUpgrade, errText)
		}
	}
}

func (u *UI) viewWorkingBody(d tokens.Tokens, isUpgrade bool) {
	title := u.t("Installing %s…", u.cfg.AppName)
	iconName := "install"
	accent := d.Accent
	switch {
	case u.cfg.Options.Mode == kitsetup.ModeUninstall:
		title = u.t("Uninstalling %s…", u.cfg.AppName)
		iconName = "trash"
		accent = d.Danger
	case isUpgrade:
		title = u.t("Upgrading %s…", u.cfg.AppName)
	}

	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(18)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
			components.IconBadge(d, iconName, accent, 52)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(title).Role(ui.RoleHeading).Level(1).Style(
					s.FontSize(20), s.FontWeight(650), s.TextColor(d.Text), s.SingleLine(true),
				)
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(func() string {
						if txt := u.stageSig.Get(); txt != "" {
							return txt
						}
						return u.t("Checking running processes…")
					}).Style(s.FontSize(12.5), s.TextColor(d.Text3), s.SingleLine(true))
					ui.Text(func() string {
						v := u.progressSig.Get()
						if v < 0 {
							return ""
						}
						return fmt.Sprintf("%d%%", int(v*100+0.5))
					}).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(d.Text2), s.SingleLine(true), s.NoShrink(true))
				})
			})
		})
		components.ProgressBar(d, "setup-progress", u.t("Installation progress"), u.progressSig, accent)
	})
}

func (u *UI) viewDoneBody(d tokens.Tokens, vib, isUpgrade bool, errText string) {
	title := u.t("Installation complete")
	if isUpgrade {
		title = u.t("Upgrade complete")
	}
	desc := u.t("%s is ready at %s", u.cfg.AppName, u.TargetDir())
	if u.cfg.Options.Mode == kitsetup.ModeUninstall {
		title = u.t("Uninstall complete")
		desc = u.t("%s has been cleanly removed from your system.", u.cfg.AppName)
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(18)).Children(func() {
		u.setupHero(d, func() {
			components.IconBadge(d, "check", d.Success, 52)
		}, title, "", desc)
		if errText != "" {
			components.Notice(d, errText, true)
		}
		if u.cfg.Options.Mode == kitsetup.ModeInstall {
			u.optionGroup(d, vib, "setup-done-options", func() {
				u.optionRow(d, "setup-launch-now",
					u.t("Launch %s now", u.cfg.AppName),
					u.t("Open the main window as soon as installation finishes"),
					u.launchSig,
				)
			})
		}
	})
}

func (u *UI) viewFooter(d tokens.Tokens, vib bool) {
	lang := u.Language()
	stage := u.Stage()
	errText := u.ErrorText()
	isUpgrade := u.IsUpgrade()

	footerBg := d.WellBg
	if vib {
		if d.Dark {
			footerBg = s.RGBA(d.WellBg.R, d.WellBg.G, d.WellBg.B, 0.45)
		} else {
			footerBg = s.RGBA(d.WellBg.R, d.WellBg.G, d.WellBg.B, 0.55)
		}
	}

	ui.Row().Style(
		s.NoShrink(true), s.Width(s.Fill), s.Padding(12, 24, 16, 24), s.Gap(8), s.Align(s.Center),
		s.Background(footerBg), s.BorderWidth(1, 0, 0, 0), s.BorderColor(d.Line1),
	).Children(func() {
		if stage == StageWorking {
			ui.Row().Style(s.Width(s.Fill), s.Height(setupButtonHeight), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(u.t("Please keep this window open while it runs")).Style(
					s.FontSize(tokens.CaptionSize), s.TextColor(d.Text3), s.SingleLine(true),
				)
			})
			return
		}

		langLabel := "EN"
		if !isChinese(lang) {
			langLabel = "中文"
		}
		components.ActionButton(d, components.ButtonGhost, "setup-lang", langLabel, "globe").
			Style(s.Height(setupButtonHeight), s.Padding(0, 10), s.Radius(setupButtonRadius)).
			OnClick(u.toggleLanguage)

		ui.Spacer()

		switch stage {
		case StageDone:
			components.ActionButton(d, components.ButtonPrimary, "setup-finish", u.t("Finish"), "check").
				Style(s.Height(setupButtonHeight), s.Padding(0, 18), s.Radius(setupButtonRadius)).
				OnClick(u.finishAndClose)
		default:
			components.ActionButton(d, components.ButtonSecondary, "setup-cancel", u.t("Cancel"), "").
				Style(
					s.Height(setupButtonHeight), s.Padding(0, 14), s.Radius(setupButtonRadius),
					s.Background(u.surfaceBg(d, vib)), s.BorderWidth(1), s.BorderColor(d.Line2),
				).
				OnClick(u.closeWindow)
			if u.cfg.Options.Mode == kitsetup.ModeUninstall {
				label := u.t("Uninstall")
				if errText != "" {
					label = u.t("Retry")
				}
				components.ActionButton(d, components.ButtonDangerSolid, "setup-primary", label, "trash").
					Style(s.Height(setupButtonHeight), s.Padding(0, 16), s.Radius(setupButtonRadius)).
					OnClick(u.runWork)
			} else {
				label := u.t("Install")
				if isUpgrade {
					label = u.t("Upgrade")
				}
				if errText != "" {
					label = u.t("Retry")
				}
				components.ActionButton(d, components.ButtonPrimary, "setup-primary", label, "install").
					Style(s.Height(setupButtonHeight), s.Padding(0, 18), s.Radius(setupButtonRadius)).
					OnClick(u.runWork)
			}
		}
	})
}
