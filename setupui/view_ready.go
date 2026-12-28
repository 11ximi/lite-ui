package setupui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/components"
	"github.com/11ximi/lite-ui/tokens"
)

func (u *UI) viewInstallReady(d tokens.Tokens, vib, isUpgrade bool, errText string) {
	lang := u.Language()
	title := u.t("Install %s", u.cfg.AppName)
	subtitle := u.t("Fresh install · You can adjust startup options later in Settings")
	if !u.cfg.FooterHint.IsEmpty() {
		subtitle = u.cfg.FooterHint.Resolve(lang)
	}
	if isUpgrade {
		title = u.t("Upgrade %s", u.cfg.AppName)
		if !u.cfg.UpgradeSubtitle.IsEmpty() {
			subtitle = u.cfg.UpgradeSubtitle.Resolve(lang)
		} else {
			subtitle = u.t("In-place upgrade · Preserves your existing settings and data")
		}
	}

	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
		u.setupHero(d, func() { u.heroBrandBadge(d) }, title, u.versionLabel(), subtitle)

		if errText != "" {
			components.Notice(d, errText, true)
		}

		// Target path field (comfortable 36px form control height).
		ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.NoShrink(true)).Children(func() {
			ui.Text(u.t("Install location")).Style(
				s.FontSize(tokens.MetaSize), s.FontWeight(500), s.TextColor(d.Text3),
			)
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				inp := ui.TextInput(u.targetDirSig).Key("setup-target-dir").Label(u.t("Install location")).
					Style(
						s.Grow(1), s.MinWidth(0), s.Height(setupFieldHeight), s.Padding(0, 12),
						s.Radius(setupFieldRadius), s.Background(u.fieldBg(d, vib)),
						s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)),
						s.Font(tokens.DefaultMonoFont), s.FontSize(12.5),
					)
				inp.OnChange(func() {
					dir := strings.TrimSpace(u.targetDirSig.Peek())
					u.mu.Lock()
					prevUpgrade := u.upgrade
					u.targetDir = dir
					u.refreshUpgradeLocked(dir)
					changed := u.upgrade != prevUpgrade
					u.mu.Unlock()
					if changed {
						u.bump()
					}
				})
				u.mu.Lock()
				hasPicker := u.cfg.ChooseDir != nil
				u.mu.Unlock()
				browse := components.ActionButton(d, components.ButtonSecondary, "setup-browse", u.t("Change…"), "folder").
					Style(
						s.Height(setupFieldHeight), s.Padding(0, 14), s.Radius(setupFieldRadius),
						s.Background(u.surfaceBg(d, vib)), s.BorderWidth(1), s.BorderColor(d.Line2),
					)
				browse.Disabled(!hasPicker)
				browse.OnClick(u.chooseDir)
			})
		})

		// Options card.
		u.optionGroup(d, vib, "setup-options", func() {
			u.optionRow(d, "setup-opt-desktop",
				u.t("Create desktop shortcut"),
				u.t("Place a %s icon on your desktop", u.cfg.AppName),
				u.desktopSig,
			)
			components.InsetDivider(d)
			u.optionRow(d, "setup-opt-startmenu",
				u.t("Create Start Menu shortcuts"),
				u.t("Find and launch %s from the Start menu", u.cfg.AppName),
				u.startMenuSig,
			)
			components.InsetDivider(d)
			startupSw := u.optionRow(d, "setup-opt-startup",
				u.t("Launch at startup"),
				u.t("Run %s automatically when you sign in to Windows", u.cfg.AppName),
				u.startupSig,
			)
			if u.cfg.SupportsSilentStart {
				startupSw.OnChange(func() {
					if !u.startupSig.Peek() {
						u.silentSig.Set(false)
					}
				})
				components.InsetDivider(d)
				silentDisabled := func() bool { return !u.startupSig.Get() }
				u.optionRow(d, "setup-opt-silent",
					u.t("Start minimized"),
					u.t("Stay in the system tray without opening the main window"),
					u.silentSig,
				).Disabled(silentDisabled).AccessDisabled(silentDisabled)
			}
		})
	})
}

func (u *UI) viewUninstallReady(d tokens.Tokens, vib bool, errText string) {
	lang := u.Language()
	subtitle := u.t("Removes the application files, shortcuts, and Windows uninstall entry.")
	if !u.cfg.UninstallSubtitle.IsEmpty() {
		subtitle = u.cfg.UninstallSubtitle.Resolve(lang)
	}

	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
		u.setupHero(d, func() {
			components.IconBadge(d, "trash", d.Danger, 52)
		}, u.t("Uninstall %s", u.cfg.AppName), u.versionLabel(), subtitle)

		if errText != "" {
			components.Notice(d, errText, true)
		}

		ui.Column().Style(
			s.Width(s.Fill), s.Padding(11, 14), s.Gap(4), s.Radius(setupCardRadius),
			s.Background(u.surfaceBg(d, vib)), s.BorderWidth(1), s.BorderColor(d.Line1), s.NoShrink(true),
		).Children(func() {
			ui.Text(u.t("Installed location")).Style(
				s.FontSize(11.5), s.FontWeight(500), s.TextColor(d.Text3),
			)
			ui.Text(u.TargetDir()).TruncateStart().TooltipTruncated().Style(
				s.Width(s.Fill), s.MinWidth(0), s.Font(tokens.DefaultMonoFont),
				s.FontSize(12.5), s.TextColor(d.Text), s.SingleLine(true),
			)
		})

		if u.cfg.ShowRemoveData || strings.TrimSpace(u.cfg.UserDataDir) != "" {
			optTitle := u.t("Also remove user settings and cache")
			if !u.cfg.RemoveDataTitle.IsEmpty() {
				optTitle = u.cfg.RemoveDataTitle.Resolve(lang)
			}
			optDesc := u.t("Removes saved settings and local cache.")
			if strings.TrimSpace(u.cfg.UserDataDir) != "" {
				optDesc = u.t("Removes saved settings and local cache in %s", u.cfg.UserDataDir)
			}
			if !u.cfg.RemoveDataSubtitle.IsEmpty() {
				optDesc = u.cfg.RemoveDataSubtitle.Resolve(lang)
			}
			u.optionGroup(d, vib, "setup-options", func() {
				u.optionRow(d, "setup-remove-data", optTitle, optDesc, u.removeSig)
			})
		}
	})
}
