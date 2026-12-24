package components

import (
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestComponentsRenderAndInteract(t *testing.T) {
	d := tokens.For(kittheme.Dark, true)
	opt := ui.NewSignal(true)
	prog := ui.NewSignal(0.5)
	clicked := false

	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		tokens.ApplyTheme(c, d, "")
		ui.Column().Children(func() {
			TitleBar(c, d, TitleBarConfig{
				Title:     "Lite App",
				BadgeText: "v1.0.0",
				IconName:  "terminal",
			})
			WorkspaceCard(d, tokens.WorkspacePaneBg(c, d), "card").Children(func() {
				HeroHeader(d, func() { IconBadge(d, "install", d.Accent, 48) }, "Install Lite App", "Version v1.0.0")
				Notice(d, "Warning banner", true)
				OptionCard(d, "opts", func() {
					OptionRow(d, "opt-desktop", "Desktop shortcut", "Place an icon on desktop", opt)
					InsetDivider(d)
				})
				ProgressBar(d, "prog", "Progress", prog, d.Accent)
				ActionButton(d, ButtonPrimary, "go", "Install", "install").OnClick(func() { clicked = true })
			})
		})
	}, 600, 520, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	tt.Frame()

	if !tt.HasText("Lite App") || !tt.HasText("v1.0.0") || !tt.HasText("Warning banner") {
		t.Fatalf("missing expected texts: %v", tt.Texts())
	}
	if err := tt.Click("Install"); err != nil {
		t.Fatalf("click Install failed: %v", err)
	}
	tt.Frame()
	if !clicked {
		t.Fatal("primary ActionButton click did not fire")
	}
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Desktop shortcut")
	if !ok || !sw.Checked {
		t.Fatalf("expected checked switch, got ok=%v checked=%v", ok, sw.Checked)
	}
	tt.ClickAt(sw.Bounds.Center())
	tt.Frame()
	if opt.Peek() {
		t.Fatal("switch click did not toggle signal")
	}
}
