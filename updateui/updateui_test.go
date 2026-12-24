package updateui

import (
	"errors"
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestUpdateSectionTogglesDownloadProgressRollbackAndDiagnostics(t *testing.T) {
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
	var toggleErr, lastErr error

	tt := ui.NewTesterWith(func() {
		ui.DynamicOn(func() uint64 { return rev.Get() }, func(uint64) {
			Section(Config{
				Tokens:      d,
				Lang:        "en",
				State:       st,
				ProgressSig: prog,
				StageSig:    stage,
				OnAutoCheck: func(on bool) error {
					if toggleErr != nil {
						return toggleErr
					}
					st.AutoCheck = on
					return nil
				},
				OnAutoInstall: func(on bool) error {
					if toggleErr != nil {
						return toggleErr
					}
					st.AutoInstall = on
					return nil
				},
				OnError:    func(err error) { lastErr = err },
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

	// Failed toggle reverts switch and invokes OnError.
	toggleErr = errors.New("save failed")
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Check for updates automatically")
	if !ok || !sw.Checked {
		t.Fatalf("expected checked auto-check switch: ok=%v sw=%+v", ok, sw)
	}
	tt.ClickAt(sw.Bounds.Center())
	tt.Frame()
	if lastErr == nil || !st.AutoCheck {
		t.Fatalf("failed toggle should preserve state and fire OnError: err=%v autoCheck=%v", lastErr, st.AutoCheck)
	}
	sw, _ = tt.AccessByRole(ui.RoleSwitch, "Check for updates automatically")
	if !sw.Checked {
		t.Fatal("auto-check switch did not revert after error")
	}
	toggleErr = nil

	// While downloading, Check for updates is disabled.
	chkBtn, ok := tt.AccessByRole(ui.RoleButton, "Check for updates")
	if !ok || !chkBtn.Disabled {
		t.Fatalf("expected disabled check button while downloading: ok=%v btn=%+v", ok, chkBtn)
	}

	// Switch to Available state -> Check enabled, plus Open release page + Download & install.
	st.Kind = KindAvailable
	rev.Update(func(v uint64) uint64 { return v + 1 })
	tt.Frame()
	if err := tt.Click("Check for updates"); err != nil {
		t.Fatal(err)
	}
	if checked != 1 {
		t.Fatalf("expected checked=1, got %d", checked)
	}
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
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) > 0 || len(w) > 0 || len(s) > 0 {
		t.Fatalf("MyGo 1.0 diagnostics non-empty: untracked=%v ownedWrites=%v staticEffects=%v", u, w, s)
	}
}
