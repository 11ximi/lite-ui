// Package appkit provides thin, state-agnostic MyGo runtime bridges connecting
// github.com/11ximi/lite-kit pure-Go engines to github.com/egoist/mygo and
// github.com/11ximi/lite-ui shared modules.
//
// appkit belongs to Layer 1C of the Lite family architecture: it eliminates
// repetitive host glue (setup CLI dispatch, MyGo updater bridging, and window
// theme/material wiring) without coupling to any application's App or Settings
// types.
package appkit

import (
	"context"
	"errors"
	"os"
	"strings"

	kitplatform "github.com/11ximi/lite-kit/platform"
	kitsetup "github.com/11ximi/lite-kit/setup"

	"github.com/11ximi/lite-ui/setupui"
)

// HasMinimizedFlag reports whether args contains the canonical silent-startup
// flag ("--minimized", case-insensitive).
func HasMinimizedFlag(args []string) bool {
	return kitplatform.HasMinimizedFlag(args)
}

// NewRepairFunc captures the current executable path immediately (before MyGo's
// updater can move the running binary aside) and returns a closure that runs
// lite-kit/setup.Engine.RepairInstallation around signed auto-updates.
func NewRepairFunc(cfg kitsetup.Config) func(context.Context) error {
	exe, err := os.Executable()
	return func(ctx context.Context) error {
		if err != nil {
			return err
		}
		return kitsetup.New(cfg, nil).RepairInstallation(ctx, exe)
	}
}

// NewRepairFuncWith builds a RepairInstallation closure with an explicit
// executable path and setup System (primarily for deterministic tests).
func NewRepairFuncWith(cfg kitsetup.Config, exe string, sys kitsetup.System) func(context.Context) error {
	return func(ctx context.Context) error {
		return kitsetup.New(cfg, sys).RepairInstallation(ctx, exe)
	}
}

// SetupCLIConfig parameterizes HandleSetupCLI for a lite-* application.
type SetupCLIConfig struct {
	// KitConfig defines the app's installer/uninstaller metadata.
	KitConfig kitsetup.Config
	// System optionally overrides the OS backend (defaults to current OS).
	System kitsetup.System
	// BuildUI constructs the interactive setupui.Config when a GUI install or
	// uninstall window is requested. If the returned Config leaves Engine nil or
	// Options.Mode unset, HandleSetupCLI fills them automatically.
	BuildUI func(opts kitsetup.Options, eng *kitsetup.Engine) setupui.Config
	// RunWindow optionally overrides setupui.RunWindow (for unit tests).
	RunWindow func(setupui.Config) error
}

// HandleSetupCLI inspects argv0 and args for Uninstall.exe invocation or
// setup/uninstall flags (--setup, --uninstall, --uninstall-worker, --silent).
//
// When handled is false, no setup flag was present and the caller should launch
// the normal application. When handled is true, exitCode is the recommended
// process exit status (0 on success, 2 on invalid arguments or running-process
// conflict, 1 on other errors).
func HandleSetupCLI(ctx context.Context, argv0 string, args []string, cfg SetupCLIConfig) (handled bool, exitCode int, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	effectiveArgs := args
	if kitsetup.IsUninstallerNameFor(argv0, cfg.KitConfig.UninstallExeName) {
		effectiveArgs = append([]string{"--uninstall"}, args...)
	}
	opts, ok, parseErr := kitsetup.Parse(effectiveArgs)
	if parseErr != nil {
		return true, 2, parseErr
	}
	if !ok {
		return false, 0, nil
	}

	eng := kitsetup.New(cfg.KitConfig, cfg.System)
	switch opts.Mode {
	case kitsetup.ModeUninstallWorker:
		if err := eng.RunWorker(ctx, opts); err != nil {
			return true, setupExitCode(err), err
		}
		return true, 0, nil

	case kitsetup.ModeInstall:
		if opts.Silent {
			if strings.TrimSpace(opts.Dir) == "" {
				opts.Dir = eng.DefaultDir()
			}
			if err := eng.Install(ctx, opts, nil); err != nil {
				return true, setupExitCode(err), err
			}
			return true, 0, nil
		}

	case kitsetup.ModeUninstall:
		if opts.Silent {
			if strings.TrimSpace(opts.Dir) == "" {
				opts.Dir = eng.DefaultDir()
			}
			if err := eng.HandOffUninstall(ctx, opts); err != nil {
				return true, setupExitCode(err), err
			}
			return true, 0, nil
		}
	}

	if cfg.BuildUI == nil {
		return true, 1, errors.New("appkit: BuildUI is required for interactive setup mode")
	}
	uiCfg := cfg.BuildUI(opts, eng)
	if uiCfg.Engine == nil {
		uiCfg.Engine = setupui.NewKitEngine(eng)
	}
	if uiCfg.Options.Mode == kitsetup.ModeNone {
		uiCfg.Options = opts
	}
	runWin := cfg.RunWindow
	if runWin == nil {
		runWin = setupui.RunWindow
	}
	if err := runWin(uiCfg); err != nil {
		return true, setupExitCode(err), err
	}
	return true, 0, nil
}

func setupExitCode(err error) int {
	var running *kitsetup.ErrProcessesRunning
	if errors.As(err, &running) {
		return 2
	}
	return 1
}
