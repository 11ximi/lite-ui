// Package languageui provides the unified instant-save interface language
// selector row built on lite-kit/i18n.
package languageui

import (
	kiti18n "github.com/11ximi/lite-kit/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/components"
	"github.com/11ximi/lite-ui/internal/langutil"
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
	lang := langutil.Normalize(cfg.Lang)
	t := func(key string) string { return catalog.Translate(lang, key) }

	title := langutil.FirstNonEmpty(cfg.Title, t("Language"))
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

	components.SettingRow(d, title, desc, func() {
		ui.Segmented(selSig, labels...).Key("language").Label(title).Style(s.FontSize(tokens.Scaled(tokens.BodySize))).OnChange(func() {
			idx := selSig.Peek()
			if idx >= 0 && idx < len(codes) && cfg.OnChange != nil {
				cfg.OnChange(codes[idx])
			}
		})
	})
}
