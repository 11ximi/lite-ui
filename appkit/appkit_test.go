package appkit

import (
	"context"
	"errors"
	"slices"
	"testing"

	kitsetup "github.com/11ximi/lite-kit/setup"
	kitupdater "github.com/11ximi/lite-kit/updater"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/setupui"
	"github.com/11ximi/lite-ui/tokens"
	"github.com/11ximi/lite-ui/updateui"
)

func TestHasMinimizedFlag(t *testing.T) {
	if !HasMinimizedFlag([]string{"--demo", "--minimized"}) {
		t.Fatal("expected --minimized to be detected")
	}
	if !HasMinimizedFlag([]string{"  --MINIMIZED "}) {
		t.Fatal("expected case-insensitive trimmed match")
	}
	if HasMinimizedFlag([]string{"--setup", "--silent"}) {
		t.Fatal("unexpected match without --minimized")
	}
}

func TestHandleSetupCLI(t *testing.T) {
	baseCfg := kitsetup.Config{
		AppExeName:     "LiteDemo.exe",
		DisplayName:    "Lite Demo",
		InstallDirName: "LiteDemo",
		Identifier:     "io.lite-demo.desktop",
		Version:        "1.2.3",
	}

	// Normal launch (no setup flags).
	handled, code, err := HandleSetupCLI(context.Background(), "LiteDemo.exe", []string{"--minimized"}, SetupCLIConfig{
		KitConfig: baseCfg,
	})
	if handled || code != 0 || err != nil {
		t.Fatalf("expected unhandled normal launch, got handled=%v code=%d err=%v", handled, code, err)
	}

	// Parse error returns exit code 2.
	handled, code, err = HandleSetupCLI(context.Background(), "LiteDemo.exe", []string{"--setup", "--dir"}, SetupCLIConfig{
		KitConfig: baseCfg,
	})
	if !handled || code != 2 || err == nil {
		t.Fatalf("expected parse error with exit 2, got handled=%v code=%d err=%v", handled, code, err)
	}

	// Uninstall.exe invocation routes to interactive uninstall window with Engine wired automatically.
	var gotMode kitsetup.Mode
	var gotEngine setupui.Engine
	handled, code, err = HandleSetupCLI(context.Background(), `C:\Apps\LiteDemo\Uninstall.exe`, nil, SetupCLIConfig{
		KitConfig: baseCfg,
		BuildUI: func(opts kitsetup.Options, _ *kitsetup.Engine) setupui.Config {
			return setupui.Config{AppName: "Lite Demo"}
		},
		RunWindow: func(cfg setupui.Config) error {
			gotMode = cfg.Options.Mode
			gotEngine = cfg.Engine
			return nil
		},
	})
	if !handled || code != 0 || err != nil {
		t.Fatalf("expected handled uninstall, got handled=%v code=%d err=%v", handled, code, err)
	}
	if gotMode != kitsetup.ModeUninstall || gotEngine == nil {
		t.Fatalf("expected ModeUninstall and wired Engine, got mode=%v eng=%v", gotMode, gotEngine)
	}

	// Running-process conflict maps to exit code 2.
	runningErr := &kitsetup.ErrProcessesRunning{
		Processes: []kitsetup.RunningProcess{{PID: 42, Path: "LiteDemo.exe"}},
	}
	handled, code, err = HandleSetupCLI(context.Background(), "LiteDemo.exe", []string{"--setup"}, SetupCLIConfig{
		KitConfig: baseCfg,
		BuildUI:   func(kitsetup.Options, *kitsetup.Engine) setupui.Config { return setupui.Config{} },
		RunWindow: func(setupui.Config) error { return runningErr },
	})
	if !handled || code != 2 || !errors.Is(err, runningErr) {
		t.Fatalf("expected running conflict exit 2, got handled=%v code=%d err=%v", handled, code, err)
	}
}

func TestMyGoUpdaterProviderRepairAndMetadata(t *testing.T) {
	var events []string
	prov := NewMyGoUpdaterProvider(MyGoUpdaterOptions{
		ReleaseURLBase: "https://github.com/11ximi/lite-demo/releases/tag/v",
		Repair: func(context.Context) error {
			events = append(events, "repair")
			return nil
		},
		EnabledFn:    func() bool { return true },
		RolledBackFn: func() string { return "0.9.0" },
		CheckFn: func(context.Context) (*mygo.Update, error) {
			events = append(events, "check")
			return &mygo.Update{Version: "v1.2.3", Notes: "Bug fixes"}, nil
		},
		InstallFn: func(_ context.Context, up *mygo.Update, progress func(int64, int64)) error {
			events = append(events, "install:"+up.Version)
			progress(50, 100)
			return nil
		},
	})

	if !prov.Enabled() {
		t.Fatal("expected provider enabled")
	}
	if prov.RolledBack() != "0.9.0" {
		t.Fatalf("unexpected RolledBack: %q", prov.RolledBack())
	}

	cand, err := prov.Check(context.Background())
	if err != nil || cand == nil {
		t.Fatalf("Check failed: cand=%v err=%v", cand, err)
	}
	if cand.Version != "1.2.3" {
		t.Fatalf("expected trimmed version 1.2.3, got %q", cand.Version)
	}
	if cand.PageURL != "https://github.com/11ximi/lite-demo/releases/tag/v1.2.3" {
		t.Fatalf("unexpected PageURL: %q", cand.PageURL)
	}

	var seenDone, seenTotal int64
	if err := cand.Install(context.Background(), func(d, tot int64) {
		seenDone, seenTotal = d, tot
	}); err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if seenDone != 50 || seenTotal != 100 {
		t.Fatalf("unexpected progress callback: %d/%d", seenDone, seenTotal)
	}
	wantEvents := []string{"repair", "check", "repair", "install:v1.2.3", "repair"}
	if !slices.Equal(events, wantEvents) {
		t.Fatalf("unexpected repair/check/install order: got %v, want %v", events, wantEvents)
	}
}

func TestConfirmMinimizedStart(t *testing.T) {
	orig := confirmStartFn
	defer func() { confirmStartFn = orig }()

	called := 0
	confirmStartFn = func() { called++ }

	ConfirmMinimizedStart(false, true)
	ConfirmMinimizedStart(true, false)
	if called != 0 {
		t.Fatalf("expected 0 calls, got %d", called)
	}
	ConfirmMinimizedStart(true, true)
	if called != 1 {
		t.Fatalf("expected 1 call, got %d", called)
	}
}

func TestSnapshotToUIStateAndSignals(t *testing.T) {
	meta := UpdateDisplayMeta{
		AppName:          "Lite Demo",
		CurrentVersion:   "1.0.0",
		Arch:             "amd64",
		AutoCheck:        true,
		AutoInstall:      true,
		UnsupportedError: "Updates unavailable.",
		FormatDownloading: func(done, total int64) string {
			if total > 0 {
				return "halfway"
			}
			return "downloading"
		},
	}

	st := SnapshotToUIState(kitupdater.Snapshot{State: kitupdater.StateUnsupported, Manual: true}, meta)
	if st.Error != "Updates unavailable." {
		t.Fatalf("expected unsupported error on manual check, got %+v", st)
	}

	dlSnap := kitupdater.Snapshot{
		State:      kitupdater.StateDownloading,
		Version:    "1.1.0",
		PageURL:    "https://example.com/v1.1.0",
		Downloaded: 50,
		Total:      100,
	}
	st = SnapshotToUIState(dlSnap, meta)
	if !st.Available || st.Kind != updateui.KindDownloading || st.Stage != "halfway" {
		t.Fatalf("unexpected downloading UI state: %+v", st)
	}

	progSig := ui.NewSignal(-1.0)
	stageSig := ui.NewSignal("")
	SyncUpdateSignals(dlSnap, progSig, stageSig, meta.FormatDownloading)
	if progSig.Peek() != 0.5 || stageSig.Peek() != "halfway" {
		t.Fatalf("unexpected synced signals: prog=%v stage=%q", progSig.Peek(), stageSig.Peek())
	}

	SyncUpdateSignals(kitupdater.Snapshot{State: kitupdater.StateReady, Version: "1.1.0"}, progSig, stageSig, meta.FormatDownloading)
	if progSig.Peek() != 1 || stageSig.Peek() != "" {
		t.Fatalf("unexpected ready signals: prog=%v stage=%q", progSig.Peek(), stageSig.Peek())
	}

	errSnap := kitupdater.Snapshot{
		State:   kitupdater.StateError,
		Version: "1.1.0",
		Err:     errors.New("network timeout"),
	}
	st = SnapshotToUIState(errSnap, meta)
	if !st.Available || st.Kind != updateui.KindAvailable || st.Error != "network timeout" {
		t.Fatalf("unexpected error UI state: %+v", st)
	}
}

func TestWindowMaterialHelpers(t *testing.T) {
	if WindowVibrancy(tokens.MaterialGlass, true) != mygo.VibrancyGlass {
		t.Fatal("expected VibrancyGlass when system material is supported")
	}
	if WindowVibrancy(tokens.MaterialGlass, false) != mygo.VibrancyNone {
		t.Fatal("expected VibrancyNone on Win10/Linux fallback")
	}
	if WindowVibrancy(tokens.MaterialOpaque, true) != mygo.VibrancyNone {
		t.Fatal("expected VibrancyNone for Opaque mode")
	}

	if got := WindowBackground(tokens.MaterialGlass, true, true); got != "#00000000" {
		t.Fatalf("expected transparent background for native glass, got %q", got)
	}
	if got := WindowBackground(tokens.MaterialGlass, true, false); got != "" {
		t.Fatalf("expected opaque background for Win10 shader fallback glass, got %q", got)
	}
	if got := WindowBackground(tokens.MaterialTransparent, true, false); got != "#00000000" {
		t.Fatalf("expected transparent background for Transparent mode, got %q", got)
	}
	if got := WindowBackground(tokens.MaterialTransparent, false, false); got != "" {
		t.Fatalf("expected opaque background when transparency disabled (Linux), got %q", got)
	}
	if got := WindowBackground(tokens.MaterialOpaque, true, true); got != "" {
		t.Fatalf("expected opaque background for Opaque mode, got %q", got)
	}
}
