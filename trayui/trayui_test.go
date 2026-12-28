package trayui

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestPanelRendersAndActs(t *testing.T) {
	ui.TakeTurn(t)
	played, opened, toggled, started := 0, 0, 0, 0
	panel := Panel{
		AppName: "Lite Demo",
		Status:  "Running · 2",
		Media: &Media{
			Title:         "Song A",
			Subtitle:      "Artist B",
			Playing:       true,
			PreviousLabel: "Previous",
			PlayLabel:     "Play",
			PauseLabel:    "Pause",
			NextLabel:     "Next",
			OnPrevious:    func() { played++ },
			OnPlayPause:   func() { played++ },
			OnNext:        func() { played++ },
		},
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

	tt := ui.NewTester(View(func() Panel { return panel }, Options{Tokens: nil, Width: 300}), 340, 520)
	defer tt.Close()

	for _, want := range []string{"Lite Demo", "Running · 2", "Song A", "Artist B", "Open Demo", "Alt+D", "Show lyrics", "Liked", "Distros", "Ubuntu", "Running"} {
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
	if err := tt.Click("Pause"); err != nil {
		t.Fatalf("click media pause: %v", err)
	}
	if played != 1 {
		t.Fatalf("media clicks = %d", played)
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
	played, opened, started := 0, 0, 0
	panel := Panel{
		AppName: "Lite Demo",
		Status:  "Running · 2",
		Media: &Media{
			Title:         "Song A",
			Subtitle:      "Artist B",
			Playing:       false,
			PreviousLabel: "Previous",
			PlayLabel:     "Play",
			PauseLabel:    "Pause",
			NextLabel:     "Next",
			OnPlayPause:   func() { played++ },
		},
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
	if it := byID["trayui-media-play"]; it == nil || it.Disabled {
		t.Fatalf("media play item wrong: %+v", it)
	} else {
		it.Click(it, nil)
		if played != 1 {
			t.Fatalf("media clicks = %d", played)
		}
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

func TestMenuHeaderItems(t *testing.T) {
	menu := Menu(Panel{AppName: "Lite Demo", Status: "Idle"})
	if items := menu.Items(); len(items) == 0 || items[0].Label != "Lite Demo · Idle" || !items[0].Disabled {
		t.Fatalf("header item wrong: %+v", items)
	}
}
