// Package components provides reusable Arc-styled MyGo 1.0 UI primitives
// built on top of github.com/11ximi/lite-ui/tokens, motion, and icons.
package components

import (
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/icons"
	"github.com/11ximi/lite-ui/motion"
	"github.com/11ximi/lite-ui/tokens"
)

// ButtonKind selects the visual face of an ActionButton.
type ButtonKind uint8

const (
	ButtonSecondary ButtonKind = iota
	ButtonPrimary
	ButtonGhost
	ButtonDestructive
	ButtonDangerSolid
)

// TitleBarMetrics holds safe inset dimensions derived from ui.TitleBar.
type TitleBarMetrics struct {
	Height       float32
	LeftPadding  float32
	RightPadding float32
}

// TitleBarLayout computes consistent titlebar height and left/right native caption insets.
func TitleBarLayout(width float32, bar ui.TitleBar) TitleBarMetrics {
	w := max(width, 0)
	return TitleBarMetrics{
		Height:       max(tokens.TitleBarHeight, bar.Height),
		LeftPadding:  min(max(bar.Left, 0), w),
		RightPadding: min(max(bar.Right, 0), w),
	}
}

// TitleBarConfig configures the shared seamless window titlebar.
type TitleBarConfig struct {
	Key        string
	DragKey    string
	DragLabel  string
	Title      string
	BadgeText  string
	IconName   string
	BrandIcon  func(size float32) ui.Element
	Background s.Color
	Actions    func()
}

// TitleBar renders a standard Arc seamless hidden titlebar with safe native caption insets.
func TitleBar(c *ui.Context, d tokens.Tokens, cfg TitleBarConfig) ui.Element {
	bar := c.TitleBar()
	size := c.Size()
	layout := func() TitleBarMetrics { return TitleBarLayout(size.Get().Width, bar.Get()) }
	key := cfg.Key
	if key == "" {
		key = "liteui-titlebar"
	}
	dragKey := cfg.DragKey
	if dragKey == "" {
		dragKey = key + "-drag"
	}
	dragLabel := cfg.DragLabel
	if dragLabel == "" {
		dragLabel = "Application title bar drag area"
	}
	bg := cfg.Background
	if bg == (s.Color{}) {
		bg = tokens.ShellChrome(c, d)
	}
	return ui.Row().Key(key).Style(
		s.NoShrink(true), s.Width(s.Fill), s.Background(bg), s.Gap(8), s.Align(s.Center),
		s.Height(func() s.Length { return s.Px(layout().Height) }),
		s.Padding(func() s.Edges {
			l := layout()
			left := max(float32(14), l.LeftPadding+8)
			right := max(float32(14), l.RightPadding+8)
			return s.Pad(0, right, 0, left)
		}),
	).Children(func() {
		if cfg.BrandIcon != nil {
			cfg.BrandIcon(16)
		} else if cfg.IconName != "" {
			if svg := icons.Get(cfg.IconName); svg != nil {
				ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.TextColor(d.Accent), s.NoShrink(true))
			}
		}
		if cfg.Title != "" {
			ui.Text(cfg.Title).Style(
				s.FontSize(tokens.MetaSize), s.FontWeight(600), s.TextColor(d.Text), s.SingleLine(true),
			)
		}
		if cfg.BadgeText != "" {
			Badge(cfg.BadgeText, d.Text2, d.SubtleFill)
		}
		ui.Box().Key(dragKey).Style(s.Grow(1), s.Height(s.Fill)).
			Role(ui.RoleGroup).Label(dragLabel).DragWindow()
		if cfg.Actions != nil {
			cfg.Actions()
		}
	})
}

// WorkspaceCard styles and returns the signature Arc rounded inner viewport container.
func WorkspaceCard(d tokens.Tokens, bg s.Color, key string) ui.Element {
	card := ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	if key != "" {
		card.Key(key)
	}
	attrs := []s.Attr{
		s.Radius(tokens.WorkspaceRadius), s.Overflow(s.Clip),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(d.CardBorder),
	}
	if d.Dark {
		attrs = append(attrs, s.Shadow(
			s.BoxShadow{X: 0, Y: 6, Blur: 24, Spread: -6, Color: s.RGBA(0, 0, 0, 0.42)},
			s.BoxShadow{Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.06), Inset: true},
		))
	} else {
		attrs = append(attrs, s.Shadow(
			s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: -4, Color: s.RGBA(15, 23, 42, 0.10)},
		))
	}
	return card.Style(attrs...)
}

// Card returns a rounded 14px Arc surface container with 1px hairline border and subtle light-mode lift.
func Card(d tokens.Tokens) ui.Element {
	attrs := []s.Attr{
		s.Width(s.Fill), s.Radius(tokens.CardRadius), s.Overflow(s.Clip),
		s.Background(d.Surface), s.BorderWidth(1), s.BorderColor(d.Line1),
	}
	if !d.Dark {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Color: d.CardShadow}))
	}
	return ui.Column().Style(attrs...)
}

// OptionCard renders a grouped list of setting or setup toggle rows inside an Arc Card.
func OptionCard(d tokens.Tokens, key string, rows func()) ui.Element {
	card := Card(d).Style(s.NoShrink(true))
	if key != "" {
		card.Key(key)
	}
	return card.Children(rows)
}

// OptionRow renders a title, optional subtitle, and right-aligned native ui.Switch.
// It returns the Switch element so callers can attach OnChange or Disabled bindings.
func OptionRow(d tokens.Tokens, key, title, desc string, sig *ui.Signal[bool]) ui.Element {
	var sw ui.Element
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(tokens.BodySize), s.FontWeight(500), s.TextColor(d.Text),
			)
			if desc != "" {
				ui.Text(desc).Style(
					s.FontSize(tokens.MetaSize), s.TextColor(d.Text3), s.LineHeight(1.35),
				)
			}
		})
		sw = ui.Switch(sig, "").Key(key).Label(title).Style(s.NoShrink(true))
	})
	return sw
}

// InsetDivider draws a 1px hairline inset 14px horizontally, matching OptionRow padding.
func InsetDivider(d tokens.Tokens) ui.Element {
	return ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Padding(0, 14), s.NoShrink(true)).Children(func() {
		ui.Divider().Style(s.Height(1), s.Width(s.Fill), s.Background(d.Line1))
	})
}

// ActionButton renders a compact Arc button with optional leading icon, hover/pressed feedback,
// and ReduceMotion-aware press scale.
func ActionButton(d tokens.Tokens, kind ButtonKind, key, label, iconName string) ui.Element {
	e := ui.ButtonBase().Label(label).Style(
		s.Gap(6), s.Height(tokens.ControlHeight), s.Padding(0, 10),
		s.Radius(tokens.ControlRadius), s.FontSize(tokens.BodySize),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
	if key != "" {
		e.Key(key)
	}
	bg, fg := d.Line1, d.Text2
	hoverBg, hoverFg := d.Line2, d.Text
	pressedBg, pressedFg := d.Line3, d.Text
	switch kind {
	case ButtonPrimary:
		bg, fg = d.AccentFill, d.OnAccent
		hoverBg, hoverFg = d.AccentHover, d.OnAccent
		pressedBg, pressedFg = d.AccentPressed, d.OnAccent
	case ButtonGhost:
		bg, fg = s.Transparent, d.Text3
		hoverBg, hoverFg = d.Line1, d.Text
		pressedBg, pressedFg = d.Line2, d.Text
	case ButtonDestructive:
		bg, fg = d.DangerSoft, d.Danger
		hoverBg, hoverFg = tokens.Mix(d.Canvas, d.Danger, 0.20), d.Danger
		pressedBg, pressedFg = tokens.Mix(d.Canvas, d.Danger, 0.26), d.Danger
	case ButtonDangerSolid:
		bg, fg = d.Danger, d.OnDanger
		hoverBg, hoverFg = d.DangerHover, d.OnDanger
		pressedBg, pressedFg = d.DangerPressed, d.OnDanger
	}
	e.Style(
		s.Background(bg), s.TextColor(fg),
		s.Hover(s.Background(hoverBg), s.TextColor(hoverFg)),
		s.Pressed(s.Background(pressedBg), s.TextColor(pressedFg)),
		s.FocusVisible(s.BorderWidth(1), s.BorderColor(d.Accent)),
		motion.ColorOutTransition(),
	)
	motion.ApplyPressScale(e)
	e.Children(func() {
		if iconName != "" {
			if svg := icons.Get(iconName); svg != nil {
				ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.NoShrink(true))
			}
		}
		weight := s.FontWeight(500)
		if kind == ButtonPrimary || kind == ButtonDangerSolid {
			weight = s.FontWeight(600)
		}
		ui.Text(label).Style(s.SingleLine(true), s.LetterSpacing(tokens.ChromeTrack), weight)
	})
	return e
}

// IconButton renders a compact square icon-only button with tooltip and press feedback.
func IconButton(d tokens.Tokens, label, iconName string) ui.Element {
	e := ui.ButtonBase().Label(label).Tooltip(label).Style(
		s.Width(tokens.CompactControlHeight), s.Height(tokens.CompactControlHeight),
		s.Align(s.Center), s.Justify(s.Center), s.Radius(tokens.ControlRadius),
		s.Background(s.Transparent), s.TextColor(d.Text3),
		s.Hover(s.Background(d.HoverSurface), s.TextColor(d.Text)),
		s.Pressed(s.Background(d.PressedSurface), s.TextColor(d.Text)),
		motion.HoverOutTransition(),
	)
	motion.ApplyPressScale(e)
	e.Children(func() {
		if svg := icons.Get(iconName); svg != nil {
			ui.Icon(svg).Style(s.FontSize(tokens.IconMd))
		}
	})
	return e
}

// DangerIconButton renders a compact icon-only button with danger hover/pressed feedback.
func DangerIconButton(d tokens.Tokens, label, iconName string) ui.Element {
	e := ui.ButtonBase().Label(label).Tooltip(label).Style(
		s.Width(tokens.ControlHeight), s.Height(tokens.ControlHeight),
		s.Align(s.Center), s.Justify(s.Center), s.Radius(tokens.ControlRadius),
		s.Background(s.Transparent), s.TextColor(d.Text3),
		s.Hover(s.Background(d.DangerSoft), s.TextColor(d.Danger)),
		s.Pressed(s.Background(tokens.Mix(d.Canvas, d.Danger, 0.22)), s.TextColor(d.Danger)),
		motion.HoverOutTransition(),
	)
	motion.ApplyPressScale(e)
	e.Children(func() {
		if svg := icons.Get(iconName); svg != nil {
			ui.Icon(svg).Style(s.FontSize(tokens.IconMd))
		}
	})
	return e
}

// Badge renders a compact pill label (such as a version tag).
func Badge(text string, fg, bg s.Color) ui.Element {
	return ui.Text(text).Style(
		s.SingleLine(true), s.FontSize(tokens.CaptionSize), s.FontWeight(500),
		s.Padding(2, 7), s.Radius(tokens.PillRadius),
		s.TextColor(fg), s.Background(bg), s.NoShrink(true),
	)
}

// IconBadge renders a rounded square icon tile tinted by accent.
func IconBadge(d tokens.Tokens, iconName string, accent s.Color, size float32) ui.Element {
	radius := max(float32(10), size*0.27)
	return ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(radius),
		s.Background(tokens.Mix(d.Surface, accent, 0.16)),
		s.BorderWidth(1), s.BorderColor(tokens.Mix(d.Line1, accent, 0.28)),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	).Children(func() {
		if svg := icons.Get(iconName); svg != nil {
			ui.Icon(svg).Style(s.FontSize(size*0.48), s.TextColor(accent))
		}
	})
}

// HeroHeader renders a leading icon/badge beside a heading and subtitle.
func HeroHeader(d tokens.Tokens, badge func(), title, subtitle string) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		if badge != nil {
			badge()
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(title).Role(ui.RoleHeading).Level(1).Style(
				s.FontSize(tokens.HeroTitleSize), s.FontWeight(600), s.TextColor(d.Text), s.SingleLine(true),
			)
			if subtitle != "" {
				ui.Text(subtitle).Style(
					s.FontSize(tokens.MetaSize), s.TextColor(d.Text3), s.LineHeight(1.35),
				)
			}
		})
	})
}

const noticeDisplayLimit = 8 << 10

func truncateNotice(text string) string {
	if len(text) <= noticeDisplayLimit {
		return text
	}
	cut := noticeDisplayLimit
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n…"
}

// Notice renders a styled inline info or error banner with leading icon and subtle enter animation.
func Notice(d tokens.Tokens, text string, isError bool) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	bg, fg, iconName := d.AccentSoft, d.Accent, "info"
	border := tokens.Mix(d.AccentSoft, d.Accent, 0.22)
	if isError {
		bg, fg, iconName = d.DangerSoft, d.Danger, "alert"
		border = tokens.Mix(d.DangerSoft, d.Danger, 0.22)
	}
	return ui.Row().Style(
		s.Width(s.Fill), s.Gap(8), s.Padding(8, 12), s.Radius(tokens.RowRadius),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
		s.Align(s.Start), s.NoShrink(true), motion.ErrorBannerTransition(),
	).Children(func() {
		if svg := icons.Get(iconName); svg != nil {
			ui.Icon(svg).Style(s.FontSize(tokens.IconSm), s.TextColor(fg), s.NoShrink(true))
		}
		ui.Text(truncateNotice(text)).Style(
			s.Grow(1), s.MinWidth(0), s.FontSize(tokens.MetaSize), s.TextColor(fg), s.LineHeight(1.4),
		)
	})
}

// ProgressBar renders MyGo's native accessible ProgressBar styled with Arc tokens.
// Values < 0 display an indeterminate animation; values in [0, 1] display determinate progress.
func ProgressBar(d tokens.Tokens, key, label string, value *ui.Signal[float64], barColor s.Color) ui.Element {
	if barColor == (s.Color{}) {
		barColor = d.Accent
	}
	el := ui.ProgressBar(value).Style(
		s.Width(s.Fill), s.Height(6), s.Radius(tokens.PillRadius),
		s.Background(d.Line2), s.TextColor(barColor),
	)
	if key != "" {
		el.Key(key)
	}
	if label != "" {
		el.Label(label)
	}
	return el
}
