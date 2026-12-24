// Package languageui provides the unified instant-save interface language
// selector row built on lite-kit/i18n.
package languageui

import (
	"strings"

	kiti18n "github.com/11ximi/lite-kit/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

var catalog = kiti18n.New(map[string]string{
	"Language":                        "语言",
	"Changes the interface language.": "切换界面显示语言。",
	"Follow system":                   "跟随系统",
})

// Config configures the shared instant-save language selector row.
type Config struct {
	Tokens tokens.Tokens
	Lang   string // active display language ("en", "zh", "zh-CN")

	Title         string
	Desc          string
	IncludeSystem bool // true: Follow system / English / 简体中文; false: 中文 / English

	// Current returns the stored language setting ("system", "en", "zh", or "zh-CN").
	Current func() string
	Watch   func() uint64
	// OnChange receives normalized kiti18n.System, kiti18n.English, or kiti18n.Chinese.
	OnChange func(code string)
}

// Row renders the canonical instant-save Language segmented selector row.
func Row(cfg Config) {
	d := cfg.Tokens
	lang := normalizeDisplayLang(cfg.Lang)
	t := func(key string) string { return catalog.Translate(lang, key) }

	title := firstNonEmpty(cfg.Title, t("Language"))
	desc := cfg.Desc
	if desc == "" && cfg.Title == "" {
		desc = t("Changes the interface language.")
	}

	var codes []string
	var labels []string
	if cfg.IncludeSystem {
		codes = []string{kiti18n.System, kiti18n.English, kiti18n.Chinese}
		labels = []string{t("Follow system"), "English", "简体中文"}
	} else {
		codes = []string{kiti18n.Chinese, kiti18n.English}
		labels = []string{"中文", "English"}
	}

	indexFor := func() int {
		cur := kiti18n.System
		if cfg.Current != nil {
			cur = kiti18n.NormalizeSetting(cfg.Current())
		}
		for i, c := range codes {
			if c == cur {
				return i
			}
		}
		return 0
	}

	selSig := ui.NewSignal(indexFor())
	if cfg.Watch != nil {
		ui.Watch(cfg.Watch, func(uint64, uint64) {
			if want := indexFor(); selSig.Peek() != want {
				selSig.Set(want)
			}
		})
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
		ui.Segmented(selSig, labels...).Key("language").Label(title).Style(s.FontSize(tokens.Scaled(tokens.BodySize))).OnChange(func() {
			idx := selSig.Peek()
			if idx >= 0 && idx < len(codes) && cfg.OnChange != nil {
				cfg.OnChange(codes[idx])
			}
		})
	})
}

func normalizeDisplayLang(lang string) string {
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
