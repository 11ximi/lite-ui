package langutil

import (
	"testing"

	kiti18n "github.com/11ximi/lite-kit/i18n"
)

func TestLangUtil(t *testing.T) {
	for _, code := range []string{"zh", "zh-CN", "zh_cn", "zh-Hans", "zh-SG", "  ZH-cn "} {
		if !IsChinese(code) || Normalize(code) != kiti18n.Chinese {
			t.Fatalf("expected %q to normalize to Chinese", code)
		}
	}
	for _, code := range []string{"", "en", "en-US", "fr"} {
		if IsChinese(code) || Normalize(code) != kiti18n.English {
			t.Fatalf("expected %q to normalize to English", code)
		}
	}
	if got := FirstNonEmpty("  ", "fallback"); got != "fallback" {
		t.Fatalf("expected fallback, got %q", got)
	}
	if got := FirstNonEmpty("custom", "fallback"); got != "custom" {
		t.Fatalf("expected custom, got %q", got)
	}
}
