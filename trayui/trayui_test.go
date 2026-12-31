package trayui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestPanelRendersAndActs(t *testing.T) {
	ui.TakeTurn(t)
	opened, toggled, started := 0, 0, 0
	panel := Panel{
		Sections: []Section{
			{Rows: []Row{
				{Key: "open", Label: "Open Demo", Hint: "Alt+D", OnClick: func() { opened++ }},
				{Key: "lyrics", Label: "Show lyrics", Switch: true, Checked: true, OnClick: func() { toggled++ }},
				{Key: "like", Label: "Liked", Checked: true, Disabled: true},
			}},
			{Title: "Distros", Rows: []Row{
				{Key: "distro-ubuntu", Label: "Ubuntu", Subtitle: "Running", Buttons: []RowButton{
					{Key: "start", Icon: "play", Label: "Start Ubuntu", OnClick: func() { started++ }},
				}},
			}},
		},
	}

	tt := ui.NewTester(View(func() Panel { return panel }, Options{Tokens: nil, Width: 300}), 340, 360)
	defer tt.Close()

	for _, want := range []string{"Open Demo", "Alt+D", "Show lyrics", "Liked", "Distros", "Ubuntu", "Running"} {
		if !tt.HasText(want) {
			t.Fatalf("panel missing %q; texts=%v", want, tt.Texts())
		}
	}
	if err := tt.Click("Open Demo"); err != nil {
		t.Fatalf("click open: %v", err)
	}
	if opened != 1 {
		t.Fatalf("open clicks = %d", opened)
	}
	if err := tt.Click("Show lyrics"); err != nil {
		t.Fatalf("click switch: %v", err)
	}
	if toggled != 1 {
		t.Fatalf("switch toggles = %d", toggled)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Start Ubuntu"); !ok {
		t.Fatalf("row action button missing; texts=%v", tt.Texts())
	}
	if err := tt.Click("Start Ubuntu"); err != nil {
		t.Fatalf("click row action: %v", err)
	}
	if started != 1 {
		t.Fatalf("row action clicks = %d", started)
	}

	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %+v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Fatalf("owned writes: %+v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %+v", got)
	}
}

func TestMenuMirrorsPanel(t *testing.T) {
	opened, started := 0, 0
	panel := Panel{
		Sections: []Section{
			{Rows: []Row{
				{Key: "open", Label: "Open Demo", OnClick: func() { opened++ }},
				{Key: "lyrics", Label: "Show lyrics", Switch: true, Checked: true, OnClick: func() {}},
			}},
			{Title: "Distros", Rows: []Row{
				{Key: "distro-ubuntu", Label: "Ubuntu", Subtitle: "Running", Buttons: []RowButton{
					{Key: "start", Icon: "play", Label: "Start Ubuntu", OnClick: func() { started++ }},
				}},
			}},
		},
	}
	menu := Menu(panel)
	byID := map[string]*mygo.MenuItem{}
	var openItem *mygo.MenuItem
	for _, it := range menu.Items() {
		byID[it.ID] = it
		if it.Label == "Open Demo" {
			openItem = it
		}
	}
	if openItem == nil {
		t.Fatal("open item missing")
	}
	openItem.Click(openItem, nil)
	if opened != 1 {
		t.Fatalf("open clicks = %d", opened)
	}
	if byID["trayui-header"] != nil || byID["trayui-media-title"] != nil {
		t.Fatal("menu should carry only action rows")
	}
	lyrics := byID["lyrics"]
	if lyrics == nil || lyrics.Type != mygo.MenuItemCheckbox || !lyrics.Checked {
		t.Fatalf("lyrics checkbox wrong: %+v", lyrics)
	}
	distro := byID["distro-ubuntu"]
	if distro == nil || len(distro.Submenu) != 1 || distro.Submenu[0].Label != "Start Ubuntu" {
		t.Fatalf("distro submenu wrong: %+v", distro)
	}
	distro.Submenu[0].Click(distro.Submenu[0], nil)
	if started != 1 {
		t.Fatalf("row action clicks = %d", started)
	}
}

func TestMenuSeparatesSections(t *testing.T) {
	menu := Menu(Panel{Sections: []Section{
		{Rows: []Row{{Key: "a", Label: "First"}}},
		{Rows: []Row{{Key: "b", Label: "Second"}}},
	}})
	items := menu.Items()
	if len(items) != 3 || items[0].Label != "First" || items[1].Label != "" || items[2].Label != "Second" {
		t.Fatalf("menu items wrong: %+v", items)
	}
}

// liteMusicPanel mirrors the Lite Music tray snapshot so the compact layout is
// measured against the busiest panel in the family.
func liteMusicPanel() Panel {
	return Panel{
		Sections: []Section{
			{Rows: []Row{{Key: "open", Label: "Open", OnClick: func() {}}}},
			{Rows: []Row{
				{Key: "like", Icon: "heart", Label: "Like", OnClick: func() {}},
				{Key: "lyrics", Label: "Show Desktop Lyrics", Switch: true, Checked: true, OnClick: func() {}},
				{Key: "lyrics-lock", Label: "Lock Desktop Lyrics", OnClick: func() {}},
			}},
			{Rows: []Row{{Key: "settings", Icon: "settings", Label: "Settings…", OnClick: func() {}}}},
			{Rows: []Row{{Key: "quit", Icon: "power", Label: "Quit", OnClick: func() {}}}},
		},
	}
}

func TestPanelCompactLayout(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(View(func() Panel { return liteMusicPanel() }, Options{}), 300, 480)
	defer tt.Close()

	open, ok := tt.Find("Open")
	if !ok {
		t.Fatal("open row missing")
	}
	if open.W > DefaultWidth-8 {
		t.Fatalf("row width = %.1f, want compact panel width %d", open.W, DefaultWidth)
	}
	quit, ok := tt.Find("Quit")
	if !ok {
		t.Fatal("quit row missing")
	}
	if quit.Y+quit.H > 210 {
		t.Fatalf("compact panel bottom = %.1f, want <= 210 DIP", quit.Y+quit.H)
	}
	if open.H > 28 {
		t.Fatalf("row height = %.1f, want <= 28 DIP", open.H)
	}
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %+v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Fatalf("owned writes: %+v", got)
	}
}

// Set LITE_UI_TRAY_PREVIEW_DIR to export light and dark compact panel previews.
func TestExportTrayPreviews(t *testing.T) {
	dir := os.Getenv("LITE_UI_TRAY_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set LITE_UI_TRAY_PREVIEW_DIR to export tray preview screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"tray-lite-music-dark.png", true},
		{"tray-lite-music-light.png", false},
	} {
		ui.TakeTurn(t)
		view := View(func() Panel { return liteMusicPanel() }, Options{})
		// The flyout hugs content between MinWidth and Width. Preview at the
		// width this English snapshot measures so no row is ellipsized.
		const previewWidth = 204
		tt := ui.NewTesterWith(view, previewWidth, 480, ui.TesterOptions{Dark: tc.dark})
		if b, ok := tt.Find("Quit"); ok {
			height := float32(int(b.Y + b.H + 8))
			tt.Close()
			tt = ui.NewTesterWith(view, previewWidth, height, ui.TesterOptions{Dark: tc.dark})
		}
		tt.Frame()
		f, err := os.Create(filepath.Join(dir, tc.name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
		tt.Close()
	}
}
