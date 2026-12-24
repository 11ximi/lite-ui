package tokens

import (
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	s "github.com/egoist/mygo/style"
)

func TestContrastInvariants(t *testing.T) {
	for _, tc := range []struct {
		name string
		base kittheme.Theme
		dark bool
	}{
		{"light", kittheme.Light, false},
		{"dark", kittheme.Dark, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := For(tc.base, tc.dark)
			if d.Dark != tc.dark {
				t.Fatalf("Dark = %v, want %v", d.Dark, tc.dark)
			}
			if got := Contrast(d.Text, d.Canvas); got < 4.5 {
				t.Fatalf("Text on Canvas contrast %.2f < 4.5", got)
			}
			if got := Contrast(d.Text2, d.Canvas); got < 4.5 {
				t.Fatalf("Text2 on Canvas contrast %.2f < 4.5", got)
			}
			if got := Contrast(d.OnAccent, d.AccentFill); got < 4.5 {
				t.Fatalf("OnAccent on AccentFill contrast %.2f < 4.5", got)
			}
			if got := Contrast(d.OnDanger, d.Danger); got < 4.5 {
				t.Fatalf("OnDanger on Danger contrast %.2f < 4.5", got)
			}
			shellBase := SidebarBase(d.Shell, d.Accent, d.Dark)
			if got := Contrast(d.Text2, shellBase); got < 4.5 {
				t.Fatalf("Text2 on shellBase contrast %.2f < 4.5", got)
			}
			if got := Contrast(d.Text3, shellBase); got < 4.5 {
				t.Fatalf("Text3 on shellBase contrast %.2f < 4.5", got)
			}
		})
	}
}

func TestForModeCustomAccentAndGlass(t *testing.T) {
	d := ForMode("dark", false, "#2db7a3")
	if !d.Dark {
		t.Fatal("expected dark mode")
	}
	if d.Accent != s.Hex("#2db7a3") {
		t.Fatalf("custom accent not applied: got %+v", d.Accent)
	}
	opaque := ShellChromeFor(d, false)
	glass := ShellChromeFor(d, true)
	if opaque.A != 255 {
		t.Fatalf("opaque shell chrome alpha = %d, want 255", opaque.A)
	}
	if glass.A >= 255 {
		t.Fatalf("vibrancy shell chrome should be translucent, alpha = %d", glass.A)
	}
	paneOpaque := WorkspacePaneBgFor(d, false)
	paneGlass := WorkspacePaneBgFor(d, true)
	if paneOpaque.A != 255 || paneGlass.A >= 255 {
		t.Fatalf("unexpected workspace pane alpha: opaque=%d glass=%d", paneOpaque.A, paneGlass.A)
	}
	cardGlass := CardGlassBg(d, MaterialGlass, true, false)
	cardOpaque := CardGlassBg(d, MaterialOpaque, true, false)
	if cardGlass.A >= 255 || cardOpaque.A != 255 {
		t.Fatalf("unexpected card glass alpha: glass=%d opaque=%d", cardGlass.A, cardOpaque.A)
	}
	if PanelGlassMaterial(d, MaterialGlass, false, false) == nil {
		t.Fatal("expected glass.Glass material for glass mode")
	}
	if PanelGlassMaterial(d, MaterialOpaque, false, false) != nil || PanelGlassMaterial(d, MaterialGlass, true, false) != nil {
		t.Fatal("opaque or reduceTransparency should return nil panel material")
	}
	if FallbackShellMaterial(d, MaterialGlass, MaterialDefaultOpacity) == nil || FallbackShellMaterial(d, MaterialOpaque, MaterialDefaultOpacity) != nil {
		t.Fatal("unexpected Win10 fallback shell material")
	}
	if got := ClampMaterialOpacity(0); got != MaterialDefaultOpacity {
		t.Fatalf("ClampMaterialOpacity(0) = %v", got)
	}
	if got := ClampMaterialOpacity(0.1); got != MaterialMinOpacity {
		t.Fatalf("ClampMaterialOpacity(0.1) = %v", got)
	}
	if got := ClampMaterialOpacity(2.0); got != MaterialMaxOpacity {
		t.Fatalf("ClampMaterialOpacity(2.0) = %v", got)
	}
}

func TestBuildUITheme(t *testing.T) {
	d := For(kittheme.Dark, true)
	th := BuildUITheme(d, "")
	if !th.Dark || th.Accent != d.AccentFill || th.Font != DefaultUIFont {
		t.Fatalf("unexpected ui.Theme: %+v", th)
	}
}
