// Package appearanceui provides the unified instant-save Appearance settings
// trio (ThemeModeRow, AccentPicker, FontPicker) built on lite-kit/theme.
package appearanceui

import (
	"fmt"
	"math"
	"strings"

	kiti18n "github.com/11ximi/lite-kit/i18n"
	kittheme "github.com/11ximi/lite-kit/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/components"
	"github.com/11ximi/lite-ui/icons"
	"github.com/11ximi/lite-ui/tokens"
)

var catalog = kiti18n.New(map[string]string{
	"Color mode": "外观模式",
	"Follow the system or choose light or dark.": "跟随系统外观，或固定为浅色、深色。",
	"Follow system": "跟随系统",
	"Light":         "浅色",
	"Dark":          "深色",
	"Accent color":  "强调色",
	"Overrides the accent; reset restores the theme's own color.": "覆盖全局强调色；重置可恢复主题默认色。",
	"Accent %s":      "强调色 %s",
	"Accent hex":     "强调色十六进制",
	"Enter #rrggbb":  "请输入 #rrggbb 格式",
	"Interface font": "界面字体",
	"Choose an installed font; empty uses the built-in stack.": "选择本机已安装字体；留空使用内置字体栈。",
	"Built-in font stack": "内置字体栈",
	"No matching fonts":   "未找到匹配字体",
	"Invalid font name":   "字体名称格式无效",
	"Window material":     "窗口材质",
	"Adjust the window shell opacity; the content tint stays readable.": "调节窗口外壳不透明度，内容区保持清晰可读。",
	"Glass":            "玻璃",
	"Transparent":      "透明",
	"Opaque":           "不透明",
	"Material opacity": "材质不透明度",
	"Higher opacity keeps text easier to read.": "更高的不透明度让文字更易辨认。",
	"Adjust Material Opacity":                   "调整材质不透明度",
	"Apply":                                     "应用",
	"Reset":                                     "重置",
})

// ThemeModeConfig configures the shared instant-save ThemeModeRow.
type ThemeModeConfig struct {
	Tokens tokens.Tokens
	Lang   string // "en", "zh", or "zh-CN"

	Title string
	Desc  string

	// Current returns "system", "light", or "dark".
	Current  func() string
	OnChange func(mode string)
}

// ThemeModeRow renders the canonical Follow system / Light / Dark switcher row.
func ThemeModeRow(cfg ThemeModeConfig) {
	d := cfg.Tokens
	lang := normalizeLang(cfg.Lang)
	t := func(key string) string { return catalog.Translate(lang, key) }

	title := firstNonEmpty(cfg.Title, t("Color mode"))
	desc := firstNonEmpty(cfg.Desc, t("Follow the system or choose light or dark."))

	current := "system"
	if cfg.Current != nil {
		current = kittheme.Normalize(cfg.Current())
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center), s.Wrap(true),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		ui.Row().Key("appearance-mode").Style(
			s.MinHeight(tokens.Scaled(tokens.ControlHeight)), s.Gap(2), s.Padding(2), s.Radius(tokens.ControlRadius),
			s.Background(d.TrackBg), s.BorderWidth(1), s.BorderColor(d.Line2), s.Wrap(true),
		).Children(func() {
			modes := []struct {
				id, icon, label string
			}{
				{"system", "system", t("Follow system")},
				{"light", "sun", t("Light")},
				{"dark", "moon", t("Dark")},
			}
			for _, m := range modes {
				mode := m
				selected := current == mode.id
				bg, fg := s.Transparent, d.Text3
				if selected {
					bg, fg = d.Surface, d.Text
					if d.Dark {
						bg = d.Inset
					}
				}
				btn := ui.ButtonBase().Key(mode.id).Label(mode.label).AccessSelected(selected).Style(
					s.MinHeight(tokens.Scaled(tokens.ControlHeight-6)), s.Padding(3, 8), s.Gap(5), s.Radius(4),
					s.FontSize(tokens.Scaled(tokens.MetaSize)), s.Background(bg), s.TextColor(fg),
					s.Hover(s.Background(d.HoverSurface), s.TextColor(d.Text)),
				)
				btn.Children(func() {
					if svg := icons.Get(mode.icon); svg != nil {
						ui.Icon(svg).Style(s.FontSize(tokens.IconXs))
					}
					weight := s.FontWeight(500)
					if selected {
						weight = s.FontWeight(600)
					}
					ui.Text(mode.label).Style(s.SingleLine(true), weight)
				})
				btn.OnClick(func() {
					if cfg.OnChange != nil {
						cfg.OnChange(mode.id)
					}
				})
			}
		})
	})
}

// AccentConfig configures the shared instant-save AccentPicker component.
type AccentConfig struct {
	Tokens tokens.Tokens
	Lang   string // "en", "zh", or "zh-CN"

	// Optional copy & accessibility overrides.
	Title            string
	Desc             string
	InputLabel       string
	ApplyLabel       string
	ApplyAccessLabel string
	ResetLabel       string
	ResetAccessLabel string
	Presets          []string // defaults to kittheme.AccentPresets

	// Current returns the currently saved normalized #rrggbb accent (or "" for theme default).
	Current func() string
	// Draft optionally binds an external draft string pointer; if nil, an internal signal is used.
	Draft *string
	// Watch optionally tracks host state revisions to resync the hex input.
	Watch func() uint64

	// OnApply is called immediately when a swatch is clicked, a valid hex is applied,
	// or Reset is clicked (with hex == "").
	OnApply func(normalizedHex string)
	// OnInvalid is called when the user submits a non-empty invalid hex string.
	OnInvalid func(raw string)
}

// AccentPicker renders the canonical Arc accent preset swatches, #rrggbb hex
// input, and Apply/Reset actions.
func AccentPicker(cfg AccentConfig) {
	d := cfg.Tokens
	lang := normalizeLang(cfg.Lang)
	t := func(key string) string { return catalog.Translate(lang, key) }
	presets := cfg.Presets
	if len(presets) == 0 {
		presets = kittheme.AccentPresets
	}

	title := firstNonEmpty(cfg.Title, t("Accent color"))
	desc := firstNonEmpty(cfg.Desc, t("Overrides the accent; reset restores the theme's own color."))
	inputLabel := firstNonEmpty(cfg.InputLabel, t("Accent hex"))
	applyLabel := firstNonEmpty(cfg.ApplyLabel, t("Apply"))
	applyAccess := firstNonEmpty(cfg.ApplyAccessLabel, applyLabel)
	resetLabel := firstNonEmpty(cfg.ResetLabel, t("Reset"))
	resetAccess := firstNonEmpty(cfg.ResetAccessLabel, resetLabel)

	readCurrent := func() string {
		if cfg.Current != nil {
			return kittheme.NormalizeAccent(cfg.Current())
		}
		return ""
	}

	initDraft := readCurrent()
	if cfg.Draft != nil {
		initDraft = *cfg.Draft
	}
	lastSaved := initDraft
	draftSig := ui.NewSignal(initDraft)
	invalidSig := ui.NewSignal(false)

	if cfg.Watch != nil {
		ui.Watch(cfg.Watch, func(uint64, uint64) {
			want := readCurrent()
			if cfg.Draft != nil {
				want = *cfg.Draft
			}
			if want != lastSaved {
				lastSaved = want
				if draftSig.Peek() != want {
					draftSig.Set(want)
				}
				invalidSig.Set(false)
			}
		})
	}

	applyHex := func(raw string) {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			invalidSig.Set(false)
			draftSig.Set("")
			if cfg.Draft != nil {
				*cfg.Draft = ""
			}
			if cfg.OnApply != nil {
				cfg.OnApply("")
			}
			return
		}
		norm := kittheme.NormalizeAccent(trimmed)
		if norm == "" {
			invalidSig.Set(true)
			if cfg.OnInvalid != nil {
				cfg.OnInvalid(trimmed)
			}
			return
		}
		invalidSig.Set(false)
		draftSig.Set(norm)
		if cfg.Draft != nil {
			*cfg.Draft = norm
		}
		if cfg.OnApply != nil {
			cfg.OnApply(norm)
		}
	}

	current := readCurrent()
	ui.Column().Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Wrap(true)).Children(func() {
			for _, hex := range presets {
				h := hex
				selected := strings.EqualFold(current, h)
				label := fmt.Sprintf(t("Accent %s"), h)
				swatch := ui.ButtonBase().Key("accent-"+h).Label(label).Tooltip(h).AccessSelected(selected).
					Style(
						s.Width(22), s.Height(22), s.Radius(tokens.PillRadius), s.Background(s.Hex(h)),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					)
				if selected {
					swatch.Style(s.BorderWidth(2), s.BorderColor(d.Text))
					swatch.Children(func() {
						if svg := icons.Get("check"); svg != nil {
							ui.Icon(svg).Style(s.FontSize(11), s.TextColor(tokens.ReadableOn(s.Hex(h))))
						}
					})
				} else {
					swatch.Style(s.BorderWidth(1), s.BorderColor(d.Line2), s.Hover(s.BorderColor(d.Text)))
				}
				swatch.OnClick(func() { applyHex(h) })
			}

			raw := ui.TextInputBase(draftSig)
			raw.Placeholder("#5e8bff")
			raw.Invalid(func() bool { return invalidSig.Get() })
			raw.OnSubmit(func() { applyHex(draftSig.Peek()) })
			raw.Key("accent-hex").Label(inputLabel).
				Style(
					s.Width(84), s.MinHeight(tokens.Scaled(tokens.ControlHeight)), s.Padding(4, 8),
					s.Radius(tokens.ControlRadius), s.Background(d.FieldBg),
					s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)),
					s.Font(tokens.DefaultMonoFont), s.FontSize(tokens.Scaled(tokens.MetaSize)),
				).
				OnChange(func() {
					v := draftSig.Peek()
					if cfg.Draft != nil {
						*cfg.Draft = v
					}
					if strings.TrimSpace(v) == "" || kittheme.ValidAccent(v) {
						invalidSig.Set(false)
					}
				})

			components.ActionButton(d, components.ButtonSecondary, "apply-accent", applyLabel, "check").
				Label(applyAccess).
				Style(s.Padding(0, 8)).
				OnClick(func() { applyHex(draftSig.Peek()) })

			if current != "" {
				components.ActionButton(d, components.ButtonGhost, "restore-accent", resetLabel, "refresh").
					Label(resetAccess).
					Style(s.Padding(0, 8)).
					OnClick(func() { applyHex("") })
			}
		})
		ui.Show(func() bool { return invalidSig.Get() }, func() {
			ui.Text(t("Enter #rrggbb")).Style(s.FontSize(tokens.Scaled(tokens.CaptionSize)), s.TextColor(d.Danger))
		})
	})
}

// InstalledFonts resolves and normalizes installed system font family names
// via MyGo's ui.FontFamilies() and lite-kit/theme.NormalizeFontChoices.
// Tests can inject listFn to avoid querying OS fonts.
func InstalledFonts(current string, listFn func() []string) []string {
	var raw []string
	if listFn != nil {
		raw = listFn()
	} else {
		for _, f := range ui.FontFamilies() {
			raw = append(raw, f.Name)
		}
	}
	return kittheme.NormalizeFontChoices(current, raw)
}

// FontConfig configures the shared instant-save FontPicker row.
type FontConfig struct {
	Tokens tokens.Tokens
	Lang   string // "en", "zh", or "zh-CN"

	Title            string
	Desc             string
	Placeholder      string
	ApplyLabel       string
	ApplyAccessLabel string
	ResetLabel       string
	ResetAccessLabel string

	Current func() string
	Choices []string
	Draft   *string
	Watch   func() uint64

	OnApply   func(fontFamily string)
	OnInvalid func(raw string)
}

// FontPicker renders the canonical Interface Font combobox row with Apply and Reset actions.
func FontPicker(cfg FontConfig) {
	d := cfg.Tokens
	lang := normalizeLang(cfg.Lang)
	t := func(key string) string { return catalog.Translate(lang, key) }

	title := firstNonEmpty(cfg.Title, t("Interface font"))
	desc := firstNonEmpty(cfg.Desc, t("Choose an installed font; empty uses the built-in stack."))
	placeholder := firstNonEmpty(cfg.Placeholder, t("Built-in font stack"))
	applyLabel := firstNonEmpty(cfg.ApplyLabel, t("Apply"))
	applyAccess := firstNonEmpty(cfg.ApplyAccessLabel, applyLabel+" "+title)
	resetLabel := firstNonEmpty(cfg.ResetLabel, t("Reset"))
	resetAccess := firstNonEmpty(cfg.ResetAccessLabel, resetLabel+" "+title)

	readCurrent := func() string {
		if cfg.Current != nil {
			return strings.TrimSpace(cfg.Current())
		}
		return ""
	}
	initDraft := readCurrent()
	if cfg.Draft != nil {
		initDraft = *cfg.Draft
	}
	lastSaved := initDraft
	draftSig := ui.NewSignal(initDraft)
	invalidSig := ui.NewSignal(false)

	if cfg.Watch != nil {
		ui.Watch(cfg.Watch, func(uint64, uint64) {
			want := readCurrent()
			if cfg.Draft != nil {
				want = *cfg.Draft
			}
			if want != lastSaved {
				lastSaved = want
				if draftSig.Peek() != want {
					draftSig.Set(want)
				}
				invalidSig.Set(false)
			}
		})
	}

	applyFont := func(raw string) {
		trimmed := strings.TrimSpace(raw)
		if !kittheme.ValidFontFamily(trimmed) {
			invalidSig.Set(true)
			if cfg.OnInvalid != nil {
				cfg.OnInvalid(trimmed)
			}
			return
		}
		invalidSig.Set(false)
		draftSig.Set(trimmed)
		if cfg.Draft != nil {
			*cfg.Draft = trimmed
		}
		if cfg.OnApply != nil {
			cfg.OnApply(trimmed)
		}
	}

	current := readCurrent()
	ui.Column().Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
				if desc != "" {
					ui.Text(desc).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
				}
			})
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
				matchesFor := func(raw string) []string {
					filter := strings.ToLower(strings.TrimSpace(raw))
					var starts, contains []string
					for _, name := range cfg.Choices {
						lower := strings.ToLower(name)
						if filter == "" {
							contains = append(contains, name)
						} else if strings.HasPrefix(lower, filter) {
							starts = append(starts, name)
						} else if strings.Contains(lower, filter) {
							contains = append(contains, name)
						}
					}
					return append(starts, contains...)
				}
				var cb *ui.ComboboxParts
				var field ui.Element
				field = ui.Row().Key("font-family-field").Ref(&field).Style(
					s.Width(210), s.MinHeight(tokens.Scaled(tokens.ControlHeight)), s.Padding(0, 6, 0, 0), s.Gap(4),
					s.Radius(tokens.ControlRadius), s.Align(s.Center),
					s.Background(d.FieldBg), s.BorderWidth(1),
					s.BorderColor(func() s.Color {
						if invalidSig.Get() {
							return d.Danger
						}
						if field.Valid() && field.FocusWithin() {
							return d.Accent
						}
						return d.Line2
					}),
				)
				field.Children(func() {
					cb = ui.ComboboxBase(draftSig)
					cb.Input.Placeholder(placeholder)
					cb.Input.OnSubmit(func() { applyFont(draftSig.Peek()) })
					cb.Input.Key("font-family").Label(title).Invalid(func() bool { return invalidSig.Get() }).
						Style(
							s.Grow(1), s.MinWidth(0), s.MinHeight(tokens.Scaled(tokens.ControlHeight-2)),
							s.Padding(4, 0, 4, 8), s.Radius(0), s.Background(s.Transparent),
							s.BorderWidth(0), s.FontSize(tokens.Scaled(tokens.BodySize)), s.TextColor(d.Text),
						).
						OnChange(func() {
							v := draftSig.Peek()
							if cfg.Draft != nil {
								*cfg.Draft = v
							}
							if kittheme.ValidFontFamily(v) {
								invalidSig.Set(false)
							}
						})
					if svg := icons.Get("chevron-down"); svg != nil {
						ui.Icon(svg).Style(s.FontSize(tokens.IconXs), s.TextColor(d.Text3), s.NoShrink(true)).IgnoreInput(true)
					}
				})
				ui.Watch(func() bool {
					f := cb.Filter()
					return cb.Open() && strings.TrimSpace(f) != "" && len(matchesFor(f)) == 0
				}, func(noMatch, _ bool) {
					if noMatch {
						cb.SetOpen(false)
					}
				})
				popupScroll := ui.NewScrollState()
				cb.Popup(func(panel ui.Element) {
					panel.TrackScroll(popupScroll).KeepScrollbars(true).ScrollbarAxes(false, true).
						Style(
							s.MinWidth(func() float32 {
								if b := field.Bounds(); b.W > 0 {
									return b.W
								}
								return 190
							}),
							s.MaxHeight(220), s.Overflow(s.Scroll), s.Padding(4), s.Gap(1),
							s.Radius(tokens.CardRadius), s.Background(d.Surface),
							s.BorderWidth(1), s.BorderColor(d.Line2),
							s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 20, Spread: -4, Color: d.CardShadow}),
						)
					ui.Dynamic(func() {
						matches := matchesFor(cb.Filter())
						for _, name := range matches {
							n := name
							item := cb.Item(n).Key("font-opt-"+n).Label(n).FocusRing(false).Style(
								s.MinHeight(tokens.ControlHeight), s.Padding(4, 8), s.Radius(tokens.ControlRadius),
								s.Background(d.Surface), s.TextColor(d.Text),
								s.Hover(s.Background(d.HoverSurface)),
								s.Pressed(s.Background(d.PressedSurface)),
								s.Focused(s.Background(d.AccentSoft)),
								s.Checked(s.Background(d.AccentSoft)),
								s.FocusVisible(s.Background(d.AccentSoft)),
							)
							item.Children(func() {
								ui.Text(n).Style(s.FontSize(tokens.BodySize), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
							})
						}
						if len(matches) == 0 {
							cb.Empty(func() {
								ui.Text(t("No matching fonts")).Style(
									s.Padding(6, 8), s.FontSize(tokens.MetaSize), s.TextColor(d.Text3),
								)
							})
						}
					})
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4, EdgeMargin: 8})

				components.ActionButton(d, components.ButtonSecondary, "apply-font", applyLabel, "check").
					Label(applyAccess).
					OnClick(func() { applyFont(draftSig.Peek()) })
				if current != "" {
					components.ActionButton(d, components.ButtonGhost, "restore-font", resetLabel, "refresh").
						Label(resetAccess).
						OnClick(func() { applyFont("") })
				}
			})
		})
		ui.Show(func() bool { return invalidSig.Get() }, func() {
			ui.Text(t("Invalid font name")).Style(s.FontSize(tokens.Scaled(tokens.CaptionSize)), s.TextColor(d.Danger))
		})
	})
}

// MaterialConfig configures the shared instant-save Window Material and
// Material Opacity settings rows.
type MaterialConfig struct {
	Tokens tokens.Tokens
	Lang   string // "en", "zh", or "zh-CN"

	ModeTitle    string
	ModeDesc     string
	OpacityTitle string
	OpacityDesc  string
	SliderLabel  string

	// Mode returns "glass", "transparent", or "opaque".
	Mode func() string
	// Opacity returns a value in [tokens.MaterialMinOpacity, tokens.MaterialMaxOpacity].
	Opacity func() float64
	Watch   func() uint64

	OnModeChange    func(mode string)
	OnOpacityChange func(opacity float64)
}

// MaterialRows renders the canonical Window Material segmented selector row
// followed by an inset divider and the linked Material Opacity slider row.
func MaterialRows(cfg MaterialConfig) {
	d := cfg.Tokens
	lang := normalizeLang(cfg.Lang)
	t := func(key string) string { return catalog.Translate(lang, key) }

	modeTitle := firstNonEmpty(cfg.ModeTitle, t("Window material"))
	modeDesc := firstNonEmpty(cfg.ModeDesc, t("Adjust the window shell opacity; the content tint stays readable."))
	opTitle := firstNonEmpty(cfg.OpacityTitle, t("Material opacity"))
	opDesc := firstNonEmpty(cfg.OpacityDesc, t("Higher opacity keeps text easier to read."))
	sliderLabel := firstNonEmpty(cfg.SliderLabel, t("Adjust Material Opacity"))

	modes := []string{tokens.MaterialGlass, tokens.MaterialTransparent, tokens.MaterialOpaque}
	labels := []string{t("Glass"), t("Transparent"), t("Opaque")}

	modeIndex := func() int {
		cur := tokens.MaterialGlass
		if cfg.Mode != nil {
			cur = tokens.NormalizeMaterial(cfg.Mode())
		}
		for i, m := range modes {
			if m == cur {
				return i
			}
		}
		return 0
	}
	readOpacity := func() float64 {
		if cfg.Opacity != nil {
			return tokens.ClampMaterialOpacity(cfg.Opacity())
		}
		return tokens.MaterialDefaultOpacity
	}

	modeSig := ui.NewSignal(modeIndex())
	opSig := ui.NewSignal(readOpacity())
	if cfg.Watch != nil {
		ui.Watch(cfg.Watch, func(uint64, uint64) {
			if idx := modeIndex(); modeSig.Peek() != idx {
				modeSig.Set(idx)
			}
			if op := readOpacity(); opSig.Peek() != op {
				opSig.Set(op)
			}
		})
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center), s.Wrap(true),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
			ui.Text(modeTitle).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
			if modeDesc != "" {
				ui.Text(modeDesc).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		ui.Segmented(modeSig, labels...).Key("window-material").Label(modeTitle).
			Style(s.FontSize(tokens.Scaled(tokens.BodySize))).
			OnChange(func() {
				idx := modeSig.Peek()
				if idx >= 0 && idx < len(modes) && cfg.OnModeChange != nil {
					cfg.OnModeChange(modes[idx])
				}
			})
	})

	components.InsetDivider(d)

	disabled := func() bool { return modeSig.Get() == 2 }
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(11, 14), s.Gap(16), s.Align(s.Center), s.Wrap(true),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(160), s.Gap(2)).Children(func() {
			ui.Text(opTitle).Style(s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500), s.TextColor(d.Text))
			if opDesc != "" {
				ui.Text(opDesc).Style(s.FontSize(tokens.Scaled(tokens.MetaSize)), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		ui.Row().Style(s.Width(210), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.StepSlider(opSig, tokens.MaterialMinOpacity, tokens.MaterialMaxOpacity, tokens.MaterialOpacityStep).
				Key("material-opacity").Label(sliderLabel).
				Disabled(disabled).AccessDisabled(disabled).
				Style(s.Grow(1), s.MinWidth(0)).
				OnChange(func() {
					v := tokens.ClampMaterialOpacity(opSig.Peek())
					if opSig.Peek() != v {
						opSig.Set(v)
					}
					if cfg.OnOpacityChange != nil {
						cfg.OnOpacityChange(v)
					}
				})
			ui.Text(func() string {
				return fmt.Sprintf("%d%%", int(math.Round(opSig.Get()*100)))
			}).Style(
				s.Width(38), s.FontSize(tokens.Scaled(tokens.MetaSize)), s.FontFeatures("tnum"),
				s.SingleLine(true), s.NoShrink(true),
				s.TextColor(func() s.Color {
					if disabled() {
						return d.Text4
					}
					return d.Text3
				}),
			)
		})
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
