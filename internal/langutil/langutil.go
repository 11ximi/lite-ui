// Package langutil provides shared language normalization and string fallback
// helpers for lite-ui's bilingual packages.
package langutil

import (
	"strings"

	kiti18n "github.com/11ximi/lite-kit/i18n"
)

// IsChinese reports whether lang identifies Simplified Chinese ("zh", "zh-CN",
// "zh-Hans", "zh-SG", case- and separator-insensitive).
func IsChinese(lang string) bool {
	norm := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(lang, "_", "-")))
	return norm == "zh" || norm == "zh-cn" || norm == "zh-hans" || norm == "zh-sg"
}

// Normalize maps a display language hint to kiti18n.Chinese or kiti18n.English.
func Normalize(lang string) string {
	if IsChinese(lang) {
		return kiti18n.Chinese
	}
	return kiti18n.English
}

// FirstNonEmpty returns a when it contains non-whitespace characters, otherwise b.
func FirstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
