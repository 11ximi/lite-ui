package components

import (
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestComponentsRenderInteractAndDiagnostics(t *testing.T) {
	d := tokens.For(kittheme.Dark, true)
	prog := ui.NewSignal(0.5)
	clicked := false
	iconClicked := false

	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		tokens.ApplyTheme(c, d, "")
		ui.Column().Children(func() {
			IconBadge(d, "install", d.Accent, 52)
			Badge("v1.0.0", d.Text2, d.SubtleFill)
			Notice(d, "Warning banner", true)
			SettingRow(d, "Demo setting", "Consistent Arc settings row.", func() {
				Badge("On", d.Success, d.SuccessSoft)
			})
			InsetDivider(d)
			ProgressBar(d, "prog", "Progress", prog, d.Accent)
			ActionButton(d, ButtonPrimary, "go", "Install", "install").OnClick(func() { clicked = true })
			IconButton(d, "Settings", "settings").OnClick(func() { iconClicked = true })
			DangerIconButton(d, "Delete", "trash")
		})
	}, 600, 420, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Frame()

	if m := TitleBarLayout(600, ui.TitleBar{Height: 32, Left: 12, Right: 138}); m.Height != tokens.TitleBarHeight || m.LeftPadding != 12 || m.RightPadding != 138 {
		t.Fatalf("unexpected titlebar layout: %+v", m)
	}
	if !tt.HasText("v1.0.0") || !tt.HasText("Warning banner") {
		t.Fatalf("missing expected texts: %v", tt.Texts())
	}
	if err := tt.Click("Install"); err != nil {
		t.Fatalf("click Install failed: %v", err)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings failed: %v", err)
	}
	tt.Frame()
	if !clicked || !iconClicked {
		t.Fatalf("button clicks did not fire: primary=%v icon=%v", clicked, iconClicked)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) > 0 || len(w) > 0 || len(s) > 0 {
		t.Fatalf("MyGo 1.0 diagnostics non-empty: untracked=%v ownedWrites=%v staticEffects=%v", u, w, s)
	}
}
