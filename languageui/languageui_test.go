package languageui

import (
	"testing"

	kiti18n "github.com/11ximi/lite-kit/i18n"
	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestLanguageRowSystemAndTwoWayModes(t *testing.T) {
	d := tokens.For(kittheme.Dark, true)

	// 3-way mode (with Follow system).
	cur := kiti18n.System
	tt := ui.NewTesterWith(func() {
		Row(Config{
			Tokens:        d,
			Lang:          "en",
			IncludeSystem: true,
			Current:       func() string { return cur },
			OnChange:      func(code string) { cur = code },
		})
	}, 520, 120, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("简体中文"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if cur != kiti18n.Chinese {
		t.Fatalf("expected zh-CN, got %q", cur)
	}
	if err := tt.Click("Follow system"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if cur != kiti18n.System {
		t.Fatalf("expected system, got %q", cur)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) > 0 || len(w) > 0 || len(s) > 0 {
		t.Fatalf("MyGo 1.0 diagnostics non-empty: untracked=%v ownedWrites=%v staticEffects=%v", u, w, s)
	}

	// 2-way mode.
	cur2 := kiti18n.Chinese
	tt2 := ui.NewTesterWith(func() {
		Row(Config{
			Tokens:        d,
			Lang:          "zh-CN",
			IncludeSystem: false,
			Current:       func() string { return cur2 },
			OnChange:      func(code string) { cur2 = code },
		})
	}, 520, 120, ui.TesterOptions{Dark: true})
	defer tt2.Close()
	tt2.Frame()
	if err := tt2.Click("English"); err != nil {
		t.Fatal(err)
	}
	tt2.Frame()
	if cur2 != kiti18n.English {
		t.Fatalf("expected en, got %q", cur2)
	}
}
