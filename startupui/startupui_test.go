package startupui

import (
	"errors"
	"testing"

	kittheme "github.com/11ximi/lite-kit/theme"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

func TestStartupRowsInstantSaveAndRollback(t *testing.T) {
	d := tokens.For(kittheme.Dark, true)
	enabled, silent := false, false
	var failErr error
	var lastErr error

	tt := ui.NewTesterWith(func() {
		ui.Column().Children(func() {
			Rows(Config{
				Tokens:  d,
				Lang:    "en",
				Enabled: func() bool { return enabled },
				Silent:  func() bool { return silent },
				OnChange: func(en, sil bool) error {
					if failErr != nil {
						return failErr
					}
					enabled, silent = en, sil
					return nil
				},
				OnError: func(err error) { lastErr = err },
			})
		})
	}, 520, 240, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Frame()

	silSw, ok := tt.AccessByRole(ui.RoleSwitch, "Start minimized")
	if !ok || !silSw.Disabled || silSw.Checked {
		t.Fatalf("expected disabled unchecked silent switch: ok=%v sw=%+v", ok, silSw)
	}
	startSw, ok := tt.AccessByRole(ui.RoleSwitch, "Launch at startup")
	if !ok || startSw.Checked {
		t.Fatalf("expected unchecked startup switch: ok=%v sw=%+v", ok, startSw)
	}

	// Enable startup -> silent becomes enabled.
	tt.ClickAt(startSw.Bounds.Center())
	tt.Frame()
	if !enabled || silent {
		t.Fatalf("expected enabled=true silent=false, got %v/%v", enabled, silent)
	}
	silSw, _ = tt.AccessByRole(ui.RoleSwitch, "Start minimized")
	if silSw.Disabled {
		t.Fatal("silent switch should be enabled once startup is on")
	}

	// Enable silent.
	tt.ClickAt(silSw.Bounds.Center())
	tt.Frame()
	if !enabled || !silent {
		t.Fatalf("expected enabled=true silent=true, got %v/%v", enabled, silent)
	}

	// Failed write reverts switch state and triggers OnError.
	failErr = errors.New("registry denied")
	tt.ClickAt(silSw.Bounds.Center())
	tt.Frame()
	if lastErr == nil || !silent {
		t.Fatalf("failed write should keep silent=true and call OnError: err=%v silent=%v", lastErr, silent)
	}
	silSw, _ = tt.AccessByRole(ui.RoleSwitch, "Start minimized")
	if !silSw.Checked {
		t.Fatal("silent switch should revert to checked after failed write")
	}

	// Turning startup off also clears silent.
	failErr = nil
	startSw, _ = tt.AccessByRole(ui.RoleSwitch, "Launch at startup")
	tt.ClickAt(startSw.Bounds.Center())
	tt.Frame()
	if enabled || silent {
		t.Fatalf("disabling startup should clear silent: enabled=%v silent=%v", enabled, silent)
	}
	if u, w, s := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(); len(u) > 0 || len(w) > 0 || len(s) > 0 {
		t.Fatalf("MyGo 1.0 diagnostics non-empty: untracked=%v ownedWrites=%v staticEffects=%v", u, w, s)
	}
}
