package appearanceui

import (
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestAccentPickerSwatchApplyAndReset(t *testing.T) {
	d := tokens.For(kittheme.Dark, true)
	current := ""
	rev := ui.NewSignal(uint64(0))
	invalidRaw := ""

	tt := ui.NewTesterWith(func() {
		ui.DynamicOn(func() uint64 { return rev.Get() }, func(uint64) {
			AccentPicker(AccentConfig{
				Tokens:  d,
				Lang:    "en",
				Current: func() string { return current },
				OnApply: func(hex string) {
					current = hex
					rev.Update(func(v uint64) uint64 { return v + 1 })
				},
				OnInvalid: func(raw string) { invalidRaw = raw },
			})
		})
	}, 620, 200, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Accent #2db7a3")
	if !ok {
		t.Fatal("missing #2db7a3 preset swatch")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if current != "#2db7a3" {
		t.Fatalf("expected #2db7a3 applied, got %q", current)
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatalf("click Reset failed: %v", err)
	}
	tt.Frame()
	if current != "" || invalidRaw != "" {
		t.Fatalf("reset failed: current=%q invalid=%q", current, invalidRaw)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) > 0 || len(w) > 0 || len(s) > 0 {
		t.Fatalf("MyGo 1.0 diagnostics non-empty: untracked=%v ownedWrites=%v staticEffects=%v", u, w, s)
	}
}
