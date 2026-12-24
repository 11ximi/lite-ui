// Package tokens derives the canonical Arc Light/Dark semantic design tokens,
// WCAG contrast guards, neutral glass helpers, and MyGo ui.Theme values from
// github.com/11ximi/lite-kit/theme.
package tokens

import (
	"math"
	"strings"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	DefaultUIFont   = kittheme.DefaultUIFontStack
	DefaultMonoFont = kittheme.DefaultMonoFontStack

	// Arc desktop typography baseline.
	CaptionSize   float32 = 12
	MetaSize      float32 = 12
	BodySize      float32 = 13
	CopySize      float32 = 14
	CardTitleSize float32 = 14
	SectionSize   float32 = 15
	HeroTitleSize float32 = 20
	StatValueSize float32 = 18

	// DirectWrite CJK clarity: no negative letter spacing on chrome/titles.
	ChromeTrack float32 = 0
	TitleTrack  float32 = 0

	// Icon size ladder.
	IconXs    float32 = 12
	IconSm    float32 = 14
	IconMd    float32 = 15
	IconLg    float32 = 16
	IconHero  float32 = 18
	IconEmpty float32 = 28

	// Layered Arc radii.
	ChipRadius      float32 = 6
	ControlRadius   float32 = 8
	RowRadius       float32 = 10
	CardRadius      float32 = 14
	WorkspaceRadius float32 = 16
	DialogRadius    float32 = 18
	PillRadius      float32 = 999

	// Standard chrome & control dimensions.
	TitleBarHeight       float32 = 36
	NavItemHeight        float32 = 30
	ControlHeight        float32 = 28
	CompactControlHeight float32 = 26
	LargeControlHeight   float32 = 32
	StatusBarHeight      float32 = 26

	PagePadding       float32 = 22
	NarrowPagePadding float32 = 16
)

// Scaled returns a reactive size getter that scales base pixels by the active
// accessibility TextScale preference (defaulting to 1.0 when unset).
func Scaled(base float32) func() float32 {
	c := ui.Current()
	return func() float32 {
		scale := c.Preferences().TextScale
		if scale <= 0 {
			scale = 1
		}
		return base * scale
	}
}

// Tokens holds the complete Arc Light/Dark semantic color system.
type Tokens struct {
	Dark                                                                 bool
	Shell, WorkspaceBg, CardBorder, SidebarActive                        s.Color
	Canvas, Sidebar, Panel, Surface, Inset                               s.Color
	SubtleFill, WellBg, TrackBg, ControlBg, FieldBg                      s.Color
	NavSelected, RowSelected, RowSelectedBorder                          s.Color
	Hover, HoverCanvas, HoverSidebar, HoverSurface                       s.Color
	Pressed, PressedSurface                                              s.Color
	Text, Text2, Text3, Text4, Muted                                     s.Color
	Hairline, Line1, Line2, Line3, Line4                                 s.Color
	BorderSubtle, Border, BorderStrong                                   s.Color
	Accent, AccentFill, AccentSoft, AccentHover, AccentPressed, OnAccent s.Color
	Selection                                                            s.Color
	Success, SuccessSoft, Warning, WarningSoft                           s.Color
	Danger, DangerSoft, DangerHover, DangerPressed, OnDanger             s.Color
	CardShadow, ModalBackdrop                                            s.Color
}

// Cached canonical palettes for the two built-in Arc themes (Light and Dark)
// to avoid repeating sRGB/WCAG luminance math on frequent theme queries.
var (
	canonicalLight = computeFor(kittheme.Light, false)
	canonicalDark  = computeFor(kittheme.Dark, true)
)

// For derives Arc semantic design tokens from a lite-kit base Theme.
func For(t kittheme.Theme, dark bool) Tokens {
	if kittheme.Builtin(t.ID) {
		dark = t.ID == "dark" || (t.ID == "system" && dark) || t.ID == ""
	}
	if !dark && t == kittheme.Light {
		return canonicalLight
	}
	if dark && t == kittheme.Dark {
		return canonicalDark
	}
	return computeFor(t, dark)
}

func computeFor(t kittheme.Theme, dark bool) Tokens {
	page, sidebar := s.Hex(t.Page), s.Hex(t.Sidebar)
	rawSurface, raise := s.Hex(t.Surface), s.Hex(t.Raise)
	text, accent := s.Hex(t.Text), s.Hex(t.Accent)

	surface := rawSurface
	if dark && Luminance(surface) <= Luminance(page)+0.002 {
		surface = Mix(page, raise, 0.45)
		if Luminance(surface) <= Luminance(page)+0.001 {
			surface = Mix(page, s.RGB(255, 255, 255), 0.04)
		}
	}
	panelSurface := surface

	var line1, line2, line3, line4 s.Color
	if dark {
		line1 = Mix(surface, text, 0.07)
		line2 = Mix(page, text, 0.10)
		line3 = Mix(page, text, 0.15)
		line4 = Mix(page, text, 0.24)
	} else {
		line1 = Mix(surface, text, 0.06)
		line2 = Mix(page, text, 0.09)
		line3 = Mix(page, text, 0.14)
		line4 = Mix(page, text, 0.22)
	}

	selection := s.Hex(t.Selection)
	if !dark && Contrast(s.RGB(255, 255, 255), accent) < 4.6 && Contrast(s.RGB(255, 255, 255), accent) >= 3.2 {
		for i := 0; i < 6 && Contrast(s.RGB(255, 255, 255), accent) < 4.6; i++ {
			accent = Mix(accent, s.RGB(0, 0, 0), 0.04)
		}
	}
	accentFill := accent
	if !dark {
		accentFill = Mix(accent, s.RGB(0, 0, 0), 0.08)
	} else {
		for i := 0; i < 8 && Contrast(s.RGB(255, 255, 255), accentFill) < 4.5; i++ {
			accentFill = Mix(accentFill, s.RGB(0, 0, 0), 0.06)
		}
	}
	accentLift := Mix(accentFill, s.RGB(0, 0, 0), 0.10)
	accentDeep := Mix(accentFill, s.RGB(0, 0, 0), 0.18)
	if dark {
		accentLift = Mix(accentFill, s.RGB(255, 255, 255), 0.12)
		accentDeep = Mix(accentFill, s.RGB(0, 0, 0), 0.20)
	}
	accentSoftT := float32(0.11)
	if dark {
		accentSoftT = 0.15
	}

	bg := page
	if Contrast(text, surface) < Contrast(text, bg) {
		bg = surface
	}
	shellBase := SidebarBase(sidebar, accent, dark)
	muted := EnsureContrast(s.Hex(t.Muted), bg, dark)
	text2 := Mix(text, muted, 0.55)
	if Contrast(text2, shellBase) < 4.5 {
		text2 = EnsureContrast(text2, shellBase, dark)
	}
	text3 := muted
	if Contrast(text3, shellBase) < 4.5 {
		text3 = EnsureContrast(text3, shellBase, dark)
	}
	text4 := Mix(muted, page, 0.35)
	success := EnsureContrast(s.Hex(t.Success), bg, dark)
	warning := EnsureContrast(s.Hex(t.Warning), bg, dark)
	danger := EnsureContrast(s.Hex(t.Danger), bg, dark)

	dangerHover := Mix(danger, s.RGB(0, 0, 0), 0.12)
	dangerPressed := Mix(danger, s.RGB(0, 0, 0), 0.22)
	if dark {
		dangerHover = Mix(danger, s.RGB(255, 255, 255), 0.12)
		dangerPressed = Mix(danger, s.RGB(0, 0, 0), 0.18)
	}

	hoverCanvas := Mix(page, text, 0.06)
	hoverSidebar := Mix(sidebar, text, 0.07)
	hoverSurface := Mix(surface, text, 0.07)
	pressedCanvas := Mix(page, text, 0.12)
	pressedSurface := Mix(surface, text, 0.13)

	var navSelected, rowSelected, rowSelectedBorder, subtleFill, wellBg, trackBg, controlBg, fieldBg, cardShadow, modalBackdrop s.Color
	if dark {
		navSelected = Mix(sidebar, text, 0.11)
		rowSelected = Mix(surface, accent, 0.11)
		rowSelectedBorder = Mix(line2, accent, 0.32)
		subtleFill = Mix(surface, page, 0.45)
		wellBg = Mix(page, text, 0.03)
		trackBg = Mix(page, sidebar, 0.55)
		controlBg = Mix(page, surface, 0.50)
		fieldBg = Mix(page, s.RGB(0, 0, 0), 0.22)
		cardShadow = s.RGBA(0, 0, 0, 0.24)
		modalBackdrop = s.RGBA(0, 0, 0, 0.48)
	} else {
		navSelected = Mix(sidebar, text, 0.08)
		rowSelected = Mix(surface, accent, 0.08)
		rowSelectedBorder = Mix(line2, accent, 0.32)
		subtleFill = Mix(surface, page, 0.58)
		wellBg = Mix(page, s.RGB(0, 0, 0), 0.025)
		trackBg = Mix(page, text, 0.05)
		controlBg = surface
		fieldBg = Mix(surface, s.RGB(0, 0, 0), 0.04)
		cardShadow = s.RGBA(0, 0, 0, 0.06)
		modalBackdrop = s.RGBA(24, 26, 44, 0.28)
	}

	shell := sidebar
	workspaceBg := page
	var cardBorder, sidebarActive s.Color
	if dark {
		if math.Abs(Luminance(workspaceBg)-Luminance(shell)) < 0.004 {
			workspaceBg = Mix(page, surface, 0.45)
		}
		cardBorder = Mix(workspaceBg, text, 0.09)
		sidebarActive = Mix(sidebar, text, 0.12)
	} else {
		if math.Abs(Luminance(workspaceBg)-Luminance(shell)) < 0.01 {
			workspaceBg = surface
		}
		cardBorder = Mix(shell, text, 0.09)
		sidebarActive = surface
	}

	return Tokens{
		Dark:              dark,
		Shell:             shell,
		WorkspaceBg:       workspaceBg,
		CardBorder:        cardBorder,
		SidebarActive:     sidebarActive,
		Canvas:            page,
		Sidebar:           sidebar,
		Panel:             panelSurface,
		Surface:           surface,
		Inset:             raise,
		SubtleFill:        subtleFill,
		WellBg:            wellBg,
		TrackBg:           trackBg,
		ControlBg:         controlBg,
		FieldBg:           fieldBg,
		NavSelected:       navSelected,
		RowSelected:       rowSelected,
		RowSelectedBorder: rowSelectedBorder,
		Hover:             hoverCanvas,
		HoverCanvas:       hoverCanvas,
		HoverSidebar:      hoverSidebar,
		HoverSurface:      hoverSurface,
		Pressed:           pressedCanvas,
		PressedSurface:    pressedSurface,
		Text:              text,
		Text2:             text2,
		Text3:             text3,
		Text4:             text4,
		Muted:             muted,
		Hairline:          line1,
		Line1:             line1,
		Line2:             line2,
		Line3:             line3,
		Line4:             line4,
		BorderSubtle:      line1,
		Border:            line2,
		BorderStrong:      line3,
		Accent:            accent,
		AccentFill:        accentFill,
		AccentSoft:        Mix(page, accent, accentSoftT),
		AccentHover:       accentLift,
		AccentPressed:     accentDeep,
		OnAccent:          ReadableOn(accentFill),
		Selection:         selection,
		Success:           success,
		SuccessSoft:       Mix(page, success, 0.14),
		Warning:           warning,
		WarningSoft:       Mix(page, warning, 0.14),
		Danger:            danger,
		DangerSoft:        Mix(page, danger, 0.13),
		DangerHover:       dangerHover,
		DangerPressed:     dangerPressed,
		OnDanger:          ReadableOn(danger),
		CardShadow:        cardShadow,
		ModalBackdrop:     modalBackdrop,
	}
}

// ForMode resolves a built-in appearance mode ("system", "light", "dark") with
// an optional custom #rrggbb accent override into Arc Tokens.
func ForMode(mode string, systemDark bool, customAccent string) Tokens {
	base := kittheme.Resolve(mode, systemDark)
	if hex := kittheme.NormalizeAccent(customAccent); hex != "" {
		base.Accent = hex
	}
	return For(base, base.Appearance == "dark")
}

// BuildUITheme produces a MyGo *ui.Theme synchronized with d.
func BuildUITheme(d Tokens, uiFont string) *ui.Theme {
	base := ui.LightTheme()
	if d.Dark {
		base = ui.DarkTheme()
	}
	base.Dark = d.Dark
	base.Background, base.Surface = d.Canvas, d.Surface
	base.SurfaceHover, base.SurfacePressed = d.HoverSurface, d.PressedSurface
	base.Text, base.TextMuted, base.Border = d.Text, d.Muted, d.Border
	base.Accent, base.AccentHover = d.AccentFill, d.AccentHover
	base.AccentPressed, base.AccentText = d.AccentPressed, d.OnAccent
	base.Success, base.Danger, base.Warning, base.Focus = d.Success, d.Danger, d.Warning, d.Accent
	base.Selection = d.Selection
	base.FontSize, base.Radius, base.Spacing = BodySize, ControlRadius, 4
	if uiFont == "" {
		uiFont = DefaultUIFont
	}
	base.Font = uiFont
	return base
}

// ApplyTheme sets the MyGo context theme to match d.
func ApplyTheme(c *ui.Context, d Tokens, uiFont string) {
	c.SetTheme(BuildUITheme(d, uiFont))
}

// Mix linearly interpolates b into a in sRGB space by factor t in [0, 1].
func Mix(a, b s.Color, t float32) s.Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	ch := func(x, y uint8) uint8 { return uint8(float32(x)*(1-t) + float32(y)*t + 0.5) }
	return s.RGB(ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B))
}

// Luminance returns the WCAG 2.1 relative luminance of c.
func Luminance(c s.Color) float64 {
	return kittheme.RelativeLuminance(c.R, c.G, c.B)
}

// Contrast returns the WCAG contrast ratio between a and b.
func Contrast(a, b s.Color) float64 {
	return kittheme.ContrastRatio(a.R, a.G, a.B, b.R, b.G, b.B)
}

// EnsureContrast nudges fg toward white (dark) or black (light) until it meets 4.5:1 against bg.
func EnsureContrast(fg, bg s.Color, dark bool) s.Color {
	target := s.RGB(0, 0, 0)
	if dark {
		target = s.RGB(255, 255, 255)
	}
	for i := 1; i <= 12 && Contrast(fg, bg) < 4.5; i++ {
		fg = Mix(fg, target, 0.05)
	}
	return fg
}

// ReadableOn chooses white when white achieves >= 4.5:1 against bg, otherwise the higher-contrast ink.
func ReadableOn(bg s.Color) s.Color {
	black, white := s.RGB(0, 0, 0), s.RGB(255, 255, 255)
	if Contrast(white, bg) >= 4.5 {
		return white
	}
	if Contrast(black, bg) >= Contrast(white, bg) {
		return black
	}
	return white
}

// SidebarBase mixes a subtle accent tint into the opaque shell color.
func SidebarBase(shell, accent s.Color, dark bool) s.Color {
	amount := float32(0.04)
	if !dark {
		amount = 0.02
	}
	return Mix(shell, accent, amount)
}

// NeutralGlass desaturates c toward its perceived luminance so OS vibrancy carries the tint.
func NeutralGlass(c s.Color, amount float32) s.Color {
	lum := uint8(0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B) + 0.5)
	out := Mix(c, s.RGB(lum, lum, lum), amount)
	out.A = c.A
	return out
}

// Window material modes and readable opacity bounds shared across lite-* apps.
const (
	MaterialGlass       = "glass"
	MaterialTransparent = "transparent"
	MaterialOpaque      = "opaque"

	MaterialMinOpacity     = 0.50
	MaterialMaxOpacity     = 0.95
	MaterialDefaultOpacity = 0.72
	MaterialOpacityStep    = 0.01

	glassPaperLight     float32 = 0.70
	glassPaperDark      float32 = 0.60
	glassCardLight      float32 = 0.46
	glassCardDark       float32 = 0.22
	glassPanelTintLight float32 = 0.88
	glassPanelTintDark  float32 = 0.84
)

// NormalizeMaterial normalizes a window material setting to "glass", "transparent", or "opaque".
func NormalizeMaterial(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case MaterialTransparent:
		return MaterialTransparent
	case MaterialOpaque:
		return MaterialOpaque
	default:
		return MaterialGlass
	}
}

// ClampMaterialOpacity clamps v into [MaterialMinOpacity, MaterialMaxOpacity],
// defaulting zero/invalid values to MaterialDefaultOpacity.
func ClampMaterialOpacity(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return MaterialDefaultOpacity
	}
	v = min(max(v, MaterialMinOpacity), MaterialMaxOpacity)
	return math.Round(v*100) / 100
}

// MaterialStrength maps an opacity in [MaterialMinOpacity, MaterialMaxOpacity] to [0, 1].
func MaterialStrength(opacity float64) float32 {
	v := ClampMaterialOpacity(opacity)
	return float32((v - MaterialMinOpacity) / (MaterialMaxOpacity - MaterialMinOpacity))
}

// ShellChrome returns the outer shell chrome color for the current window vibrancy state.
func ShellChrome(c *ui.Context, d Tokens) s.Color {
	return ShellChromeFor(d, c != nil && c.Vibrancy().Peek())
}

// ShellChromeFor returns the outer shell chrome color for an explicit vibrancy flag
// using the canonical Glass mode and default opacity (0.72).
func ShellChromeFor(d Tokens, vibrancy bool) s.Color {
	return ShellChromeWith(d, MaterialGlass, MaterialDefaultOpacity, vibrancy, false)
}

// ShellChromeWith computes the outer shell color for the active material mode,
// opacity slider value, OS vibrancy availability, and Win10 transparent mode support.
func ShellChromeWith(d Tokens, mode string, opacity float64, vibrancy, allowTransparent bool) s.Color {
	base := SidebarBase(d.Shell, d.Accent, d.Dark)
	m := NormalizeMaterial(mode)
	t := MaterialStrength(opacity)
	switch m {
	case MaterialGlass:
		if vibrancy {
			glassBase := NeutralGlass(base, 0.85)
			if d.Dark {
				return s.RGBA(glassBase.R, glassBase.G, glassBase.B, 0.16+0.22*t)
			}
			light := Mix(glassBase, s.RGB(255, 255, 255), 0.25)
			return s.RGBA(light.R, light.G, light.B, 0.54+0.24*t)
		}
	case MaterialTransparent:
		if allowTransparent {
			alpha := float32(0.66) + 0.28*t
			return s.RGBA(base.R, base.G, base.B, alpha)
		}
	}
	return base
}

// WorkspacePaneBg returns the rounded inner Arc workspace card background.
func WorkspacePaneBg(c *ui.Context, d Tokens) s.Color {
	return WorkspacePaneBgFor(d, c != nil && c.Vibrancy().Peek())
}

// WorkspacePaneBgFor returns the rounded inner Arc workspace card background for an explicit vibrancy flag.
func WorkspacePaneBgFor(d Tokens, vibrancy bool) s.Color {
	return WorkspacePaneBgWith(d, MaterialGlass, vibrancy, false)
}

// WorkspacePaneBgWith computes the inner workspace surface for the active material mode.
// In Glass mode (with OS vibrancy or Win10 shader fallback), it stays softly translucent
// (0.60 dark / 0.70 light); in Transparent or Opaque mode it stays opaque for legibility.
func WorkspacePaneBgWith(d Tokens, mode string, vibrancy, fallbackGlass bool) s.Color {
	if NormalizeMaterial(mode) == MaterialGlass && (vibrancy || fallbackGlass) {
		base := NeutralGlass(d.WorkspaceBg, 0.85)
		if d.Dark {
			return s.RGBA(base.R, base.G, base.B, glassPaperDark)
		}
		return s.RGBA(base.R, base.G, base.B, glassPaperLight)
	}
	return d.WorkspaceBg
}

// CardGlassBg returns a translucent frosted card surface when Glass material is
// active so content cards let the underlying glass breathe instead of punching
// opaque rectangles out of the workspace.
func CardGlassBg(d Tokens, mode string, vibrancy, fallbackGlass bool) s.Color {
	if NormalizeMaterial(mode) == MaterialGlass && (vibrancy || fallbackGlass) {
		base := NeutralGlass(d.Surface, 0.82)
		if d.Dark {
			return s.RGBA(base.R, base.G, base.B, glassCardDark)
		}
		return s.RGBA(base.R, base.G, base.B, glassCardLight)
	}
	return d.Surface
}

// PanelGlassMaterial returns the Liquid Glass material used by modals, popovers,
// and flyouts; returns nil when Opaque or accessibility contrast/transparency
// preferences disable translucency.
func PanelGlassMaterial(d Tokens, mode string, reduceTransparency, highContrast bool) ui.Material {
	if NormalizeMaterial(mode) == MaterialOpaque || reduceTransparency || highContrast {
		return nil
	}
	alpha := glassPanelTintLight
	if d.Dark {
		alpha = glassPanelTintDark
	}
	return glass.Glass{Tint: d.Surface.Alpha(alpha)}
}

// FallbackShellMaterial returns a shader-based frosted glass shell material for
// Windows 10 and Windows 11 21H2 hosts that lack native DWM system backdrops.
func FallbackShellMaterial(d Tokens, mode string, opacity float64) ui.Material {
	if NormalizeMaterial(mode) != MaterialGlass {
		return nil
	}
	base := SidebarBase(d.Shell, d.Accent, d.Dark)
	t := MaterialStrength(opacity)
	return glass.Glass{
		Tint:    base.Alpha(0.18 + 0.32*t),
		Clarity: 0.55 * (1 - t),
	}
}

// SettingsGlassBg returns a denser glass background suitable for layered settings panels.
func SettingsGlassBg(d Tokens) s.Color {
	base := d.WorkspaceBg
	if !d.Dark {
		base = d.Panel
	}
	base = NeutralGlass(base, 0.88)
	if d.Dark {
		return s.RGBA(base.R, base.G, base.B, 0.72)
	}
	return s.RGBA(base.R, base.G, base.B, 0.82)
}

// ModalGlassBg returns the frosted backdrop surface for centered modal dialogs.
func ModalGlassBg(d Tokens) s.Color {
	base := d.WorkspaceBg
	if !d.Dark {
		base = d.Panel
	}
	base = NeutralGlass(base, 0.85)
	if d.Dark {
		return s.RGBA(base.R, base.G, base.B, 0.85)
	}
	return s.RGBA(base.R, base.G, base.B, 0.88)
}

// ModalSidebarBg returns the frosted surface for modal or flyout sidebars.
func ModalSidebarBg(d Tokens) s.Color {
	base := NeutralGlass(d.Shell, 0.85)
	if d.Dark {
		return s.RGBA(base.R, base.G, base.B, 0.85)
	}
	return s.RGBA(base.R, base.G, base.B, 0.89)
}
