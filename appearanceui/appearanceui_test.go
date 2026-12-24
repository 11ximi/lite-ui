package appearanceui

import (
	"slices"
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestAppearanceSuiteAndDiagnostics(t *testing.T) {
	d := tokens.For(kittheme.Dark, true)
	mode := "system"
	accent := ""
	font := ""
	rev := ui.NewSignal(uint64(0))
	invalidAccent := ""
	invalidFont := ""
	choices := InstalledFonts("", func() []string {
		return []string{"Segoe UI", "Consolas", "Bad,Font", "consolas"}
	})
	if !slices.Equal(choices, []string{"Consolas", "Segoe UI"}) {
		t.Fatalf("unexpected InstalledFonts: %v", choices)
	}

	tt := ui.NewTesterWith(func() {
		ui.DynamicOn(func() uint64 { return rev.Get() }, func(uint64) {
			ui.Column().Children(func() {
				ThemeModeRow(ThemeModeConfig{
					Tokens:  d,
					Lang:    "en",
					Current: func() string { return mode },
					OnChange: func(next string) {
						mode = next
						rev.Update(func(v uint64) uint64 { return v + 1 })
					},
				})
				AccentPicker(AccentConfig{
					Tokens:  d,
					Lang:    "en",
					Current: func() string { return accent },
					OnApply: func(hex string) {
						accent = hex
						rev.Update(func(v uint64) uint64 { return v + 1 })
					},
					OnInvalid: func(raw string) { invalidAccent = raw },
				})
				FontPicker(FontConfig{
					Tokens:  d,
					Lang:    "en",
					Current: func() string { return font },
					Choices: choices,
					OnApply: func(f string) {
						font = f
						rev.Update(func(v uint64) uint64 { return v + 1 })
					},
					OnInvalid: func(raw string) { invalidFont = raw },
				})
			})
		})
	}, 640, 420, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Frame()

	// Theme mode click.
	if err := tt.Click("Light"); err != nil {
		t.Fatalf("click Light failed: %v", err)
	}
	tt.Frame()
	if mode != "light" {
		t.Fatalf("expected mode=light, got %q", mode)
	}

	// Accent swatch + Reset.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Accent #2db7a3")
	if !ok {
		t.Fatal("missing #2db7a3 preset swatch")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if accent != "#2db7a3" {
		t.Fatalf("expected #2db7a3 applied, got %q", accent)
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatalf("click Reset failed: %v", err)
	}
	tt.Frame()
	if accent != "" || invalidAccent != "" {
		t.Fatalf("reset failed: accent=%q invalid=%q", accent, invalidAccent)
	}

	// Font combobox select + Apply + Reset.
	combo, ok := tt.AccessByRole(ui.RoleComboBox, "Interface font")
	if !ok {
		t.Fatal("missing Interface font combobox")
	}
	tt.ClickAt(combo.Bounds.Center())
	tt.Frame()
	opt, ok := tt.AccessByRole(ui.RoleListItem, "Segoe UI")
	if !ok {
		t.Fatalf("missing Segoe UI combobox option: %v", tt.Texts())
	}
	tt.ClickAt(opt.Bounds.Center())
	tt.Frame()
	applyFontBtn, ok := tt.AccessByRole(ui.RoleButton, "Apply Interface font")
	if !ok {
		t.Fatal("missing Apply Interface font button")
	}
	tt.ClickAt(applyFontBtn.Bounds.Center())
	tt.Frame()
	if font != "Segoe UI" || invalidFont != "" {
		t.Fatalf("font apply failed: font=%q invalid=%q", font, invalidFont)
	}
	resetFontBtn, ok := tt.AccessByRole(ui.RoleButton, "Reset Interface font")
	if !ok {
		t.Fatal("missing Reset Interface font button")
	}
	tt.ClickAt(resetFontBtn.Bounds.Center())
	tt.Frame()
	if font != "" {
		t.Fatalf("font reset failed: font=%q", font)
	}

	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) > 0 || len(w) > 0 || len(s) > 0 {
		t.Fatalf("MyGo 1.0 diagnostics non-empty: untracked=%v ownedWrites=%v staticEffects=%v", u, w, s)
	}
}
