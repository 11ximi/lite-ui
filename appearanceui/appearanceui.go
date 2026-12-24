// Package appearanceui provides the unified instant-save Accent Color picker
// (preset swatches + #rrggbb input + apply/reset) built on lite-kit/theme.
package appearanceui

import (
	"fmt"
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
	"Accent color": "强调色",
	"Overrides the accent; reset restores the theme's own color.": "覆盖全局强调色；重置可恢复主题默认色。",
	"Accent %s":  "强调色 %s",
	"Accent hex": "强调色十六进制",
	"Apply":      "应用",
	"Reset":      "重置",
})

// AccentConfig configures the shared AccentPicker component.
type AccentConfig struct {
	Tokens tokens.Tokens
	Lang   string // "en", "zh", or "zh-CN"

	// Optional copy & accessibility overrides.
	Title      string
	Desc       string
	InputLabel string
	ApplyLabel string
	ResetLabel string
	Presets    []string // defaults to kittheme.AccentPresets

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
	presets := cfg.Presets
	if len(presets) == 0 {
		presets = kittheme.AccentPresets
	}

	title := firstNonEmpty(cfg.Title, catalog.Translate(lang, "Accent color"))
	desc := firstNonEmpty(cfg.Desc, catalog.Translate(lang, "Overrides the accent; reset restores the theme's own color."))
	inputLabel := firstNonEmpty(cfg.InputLabel, catalog.Translate(lang, "Accent hex"))
	applyLabel := firstNonEmpty(cfg.ApplyLabel, catalog.Translate(lang, "Apply"))
	resetLabel := firstNonEmpty(cfg.ResetLabel, catalog.Translate(lang, "Reset"))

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
	draftSig := ui.NewSignal(initDraft)
	invalidSig := ui.NewSignal(false)

	if cfg.Watch != nil {
		ui.Watch(cfg.Watch, func(uint64, uint64) {
			want := readCurrent()
			if cfg.Draft != nil {
				want = *cfg.Draft
			}
			if draftSig.Peek() != want {
				draftSig.Set(want)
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
	ui.Column().Style(s.Width(s.Fill), s.Padding(11, 14), s.Gap(10)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(tokens.BodySize), s.FontWeight(500), s.TextColor(d.Text))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(tokens.MetaSize), s.TextColor(d.Text3), s.LineHeight(1.35))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			for _, hex := range presets {
				h := hex
				selected := strings.EqualFold(current, h)
				label := fmt.Sprintf(catalog.Translate(lang, "Accent %s"), h)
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
					s.Width(96), s.Height(tokens.ControlHeight), s.Padding(0, 10),
					s.Radius(tokens.ControlRadius), s.Background(d.FieldBg),
					s.BorderWidth(1), s.BorderColor(d.Line2), s.Focused(s.BorderColor(d.Accent)),
					s.Font(tokens.DefaultMonoFont), s.FontSize(tokens.MetaSize),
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
				OnClick(func() { applyHex(draftSig.Peek()) })

			if current != "" {
				components.ActionButton(d, components.ButtonGhost, "restore-accent", resetLabel, "refresh").
					OnClick(func() { applyHex("") })
			}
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
