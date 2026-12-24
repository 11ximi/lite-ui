package setupui

import (
	"context"
	"path/filepath"

	kitsetup "github.com/11ximi/lite-kit/setup"
)

// Engine abstracts installer/uninstaller filesystem and OS operations so the UI
// can talk directly to github.com/11ximi/lite-kit/setup or a test fake.
type Engine interface {
	DefaultDir() string
	IsInstalled(dir string) bool
	ReadAutoStart() (enabled, silent bool)
	Install(ctx context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error
	Uninstall(ctx context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error
	HandOffUninstall(ctx context.Context, opts kitsetup.Options) error
	Launch(exe, dir string) error
}

// kitEngineAdapter bridges *kitsetup.Engine to Engine.
type kitEngineAdapter struct {
	eng *kitsetup.Engine
}

// NewKitEngine adapts a *github.com/11ximi/lite-kit/setup.Engine for setupui.
func NewKitEngine(eng *kitsetup.Engine) Engine {
	return kitEngineAdapter{eng: eng}
}

func (a kitEngineAdapter) DefaultDir() string {
	return a.eng.DefaultDir()
}

func (a kitEngineAdapter) IsInstalled(dir string) bool {
	return a.eng.IsInstalled(dir)
}

func (a kitEngineAdapter) ReadAutoStart() (bool, bool) {
	if a.eng == nil || a.eng.Sys == nil {
		return false, false
	}
	return a.eng.Sys.ReadAutoStart()
}

func (a kitEngineAdapter) Install(ctx context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error {
	return a.eng.Install(ctx, opts, progress)
}

func (a kitEngineAdapter) Uninstall(ctx context.Context, opts kitsetup.Options, progress func(kitsetup.Progress)) error {
	return a.eng.Uninstall(ctx, opts, progress)
}

func (a kitEngineAdapter) HandOffUninstall(ctx context.Context, opts kitsetup.Options) error {
	return a.eng.HandOffUninstall(ctx, opts)
}

func (a kitEngineAdapter) Launch(exe, dir string) error {
	if dir == "" {
		dir = filepath.Dir(exe)
	}
	return a.eng.Sys.Launch(exe, dir)
}
