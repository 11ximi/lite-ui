package updateui

import (
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestUpdateSectionTogglesDownloadProgressAndActions(t *testing.T) {
	d := tokens.For(kittheme.Dark, true)
	rev := ui.NewSignal(uint64(0))
	prog := ui.NewSignal(0.25)
	stage := ui.NewSignal("1.0 MiB / 4.0 MiB")
	st := State{
		AppName:        "Lite App",
		CurrentVersion: "0.5.0",
		Arch:           "amd64",
		AutoCheck:      true,
		Available:      true,
		Version:        "0.6.0",
		PageURL:        "https://example.com/releases/v0.6.0",
		Kind:           KindDownloading,
		Stage:          "1.0 MiB / 4.0 MiB",
	}
	var checked, downloaded, installed, opened int

	tt := ui.NewTesterWith(func() {
		ui.DynamicOn(func() uint64 { return rev.Get() }, func(uint64) {
			Section(Config{
				Tokens:      d,
				Lang:        "en",
				State:       st,
				ProgressSig: prog,
				StageSig:    stage,
				OnAutoCheck: func(on bool) { st.AutoCheck = on },
				OnAutoInstall: func(on bool) {
					st.AutoInstall = on
				},
				OnCheck:    func() { checked++ },
				OnDownload: func() { downloaded++ },
				OnInstall:  func(bool) { installed++ },
				OnOpenPage: func(string) { opened++ },
			})
		})
	}, 620, 420, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Frame()

	if !tt.HasText("25%") || !tt.HasText("1.0 MiB / 4.0 MiB") {
		t.Fatalf("missing download progress: %v", tt.Texts())
	}
	prog.Set(0.75)
	stage.Set("3.0 MiB / 4.0 MiB")
	tt.Frame()
	if !tt.HasText("75%") || !tt.HasText("3.0 MiB / 4.0 MiB") {
		t.Fatalf("fine-grained progress signal did not refresh: %v", tt.Texts())
	}

	if err := tt.Click("Check for updates"); err != nil {
		t.Fatal(err)
	}
	if checked != 1 {
		t.Fatalf("expected checked=1, got %d", checked)
	}

	// Switch to Available state -> Open release page + Download & install.
	st.Kind = KindAvailable
	rev.Update(func(v uint64) uint64 { return v + 1 })
	tt.Frame()
	if err := tt.Click("Open release page"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Download & install"); err != nil {
		t.Fatal(err)
	}
	if opened != 1 || downloaded != 1 {
		t.Fatalf("expected opened=1 downloaded=1, got %d/%d", opened, downloaded)
	}

	// Switch to Ready -> Restart & update.
	st.Kind = KindReady
	rev.Update(func(v uint64) uint64 { return v + 1 })
	tt.Frame()
	if err := tt.Click("Restart & update"); err != nil {
		t.Fatal(err)
	}
	if installed != 1 {
		t.Fatalf("expected installed=1, got %d", installed)
	}
}
