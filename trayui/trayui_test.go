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

func TestFamilyPanelSkeleton(t *testing.T) {
	ui.TakeTurn(t)
	var calls []string
	panel := FamilyPanel(FamilyOptions{
		Labels:   FamilyLabels{Show: "Show window", Settings: "Settings…", Quit: "Quit"},
		ShowHint: "Alt+C",
		Show:     func() { calls = append(calls, "show") },
		Settings: func() { calls = append(calls, "settings") },
		Quit:     func() { calls = append(calls, "quit") },
		Extra: []Section{{Rows: []Row{
			{Key: "pause", Icon: "pause", Label: "Pause", OnClick: func() { calls = append(calls, "pause") }},
		}}},
	})
	var keys []string
	for _, sec := range panel.Sections {
		for _, row := range sec.Rows {
			keys = append(keys, row.Key)
		}
	}
	if len(keys) != 4 || keys[0] != "show" || keys[1] != "pause" || keys[2] != "settings" || keys[3] != "quit" {
		t.Fatalf("family row order = %v, want [show pause settings quit]", keys)
	}
	if hint := panel.Sections[0].Rows[0].Hint; hint != "Alt+C" {
		t.Fatalf("show hint = %q, want Alt+C", hint)
	}

	tt := ui.NewTester(View(func() Panel { return panel }, Options{}), 260, 240)
	defer tt.Close()
	for _, label := range []string{"Show window", "Pause", "Settings…", "Quit"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	want := []string{"show", "pause", "settings", "quit"}
	if len(calls) != len(want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Fatalf("calls = %v, want %v", calls, want)
		}
	}
}

func TestFamilyPanelOmitsNilSettings(t *testing.T) {
	panel := FamilyPanel(FamilyOptions{
		Labels: FamilyLabels{Show: "Show window", Quit: "Quit"},
		Show:   func() {},
		Quit:   func() {},
	})
	if len(panel.Sections) != 2 {
		t.Fatalf("sections = %d, want 2 (show, quit)", len(panel.Sections))
	}
	for _, sec := range panel.Sections {
		for _, row := range sec.Rows {
			if row.Key == "settings" {
				t.Fatal("nil Settings should omit the settings row")
			}
		}
	}
	if got := panel.Sections[1].Rows[0].Key; got != "quit" {
		t.Fatalf("last row = %q, want quit", got)
	}
}

func TestRowHintStaysInsideHoverTarget(t *testing.T) {
	ui.TakeTurn(t)
	opened := 0
	panel := Panel{Sections: []Section{{Rows: []Row{
		{Key: "open", Label: "Open Demo", Hint: "Alt+D", OnClick: func() { opened++ }},
	}}}}
	tt := ui.NewTester(View(func() Panel { return panel }, Options{}), 260, 120)
	defer tt.Close()
	if err := tt.Click("Alt+D"); err != nil {
		t.Fatalf("click hint: %v", err)
	}
	if opened != 1 {
		t.Fatalf("clicking the hint did not reach the row: clicks=%d", opened)
	}
}

func TestRowsReserveIconColumn(t *testing.T) {
	ui.TakeTurn(t)
	panel := Panel{Sections: []Section{{Rows: []Row{
		{Key: "icon", Icon: "heart", Label: "With icon"},
		{Key: "plain", Label: "No icon"},
	}}}}
	tt := ui.NewTester(View(func() Panel { return panel }, Options{}), 260, 160)
	defer tt.Close()
	withIcon, ok := tt.Find("With icon")
	if !ok {
		t.Fatal("icon row missing")
	}
	plain, ok := tt.Find("No icon")
	if !ok {
		t.Fatal("plain row missing")
	}
	if withIcon.X != plain.X {
		t.Fatalf("label left edges differ: with icon %.1f, without %.1f", withIcon.X, plain.X)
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
		const previewWidth = 226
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
