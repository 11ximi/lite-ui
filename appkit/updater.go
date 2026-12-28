package appkit

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	kitupdater "github.com/11ximi/lite-kit/updater"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/updateui"
)

// MyGoUpdaterOptions configures NewMyGoUpdaterProvider.
type MyGoUpdaterOptions struct {
	// ReleaseURLBase is an optional prefix (such as
	// "https://github.com/11ximi/lite-wsl/releases/tag/v") used to build
	// Candidate.PageURL from the discovered version string.
	ReleaseURLBase string
	// Repair optionally repairs an existing registered installation (manifest
	// entries and Uninstall.exe) before checking and before/after installing an
	// update.
	Repair func(context.Context) error

	// Optional hooks for unit testing without accessing mygo.Updater.
	EnabledFn    func() bool
	RolledBackFn func() string
	CheckFn      func(context.Context) (*mygo.Update, error)
	InstallFn    func(context.Context, *mygo.Update, func(downloaded, total int64)) error
}

type mygoUpdaterProvider struct {
	opts MyGoUpdaterOptions
}

// NewMyGoUpdaterProvider bridges mygo.Updater (and optional pre/post
// RepairInstallation hooks) to lite-kit/updater.Provider.
func NewMyGoUpdaterProvider(opts MyGoUpdaterOptions) kitupdater.Provider {
	return mygoUpdaterProvider{opts: opts}
}

func (p mygoUpdaterProvider) Enabled() bool {
	if p.opts.EnabledFn != nil {
		return p.opts.EnabledFn()
	}
	return mygo.Updater.Enabled()
}

func (p mygoUpdaterProvider) RolledBack() string {
	if p.opts.RolledBackFn != nil {
		return p.opts.RolledBackFn()
	}
	return mygo.Updater.RolledBack()
}

func (p mygoUpdaterProvider) Check(ctx context.Context) (*kitupdater.Candidate, error) {
	if p.opts.Repair != nil {
		if err := p.opts.Repair(ctx); err != nil {
			return nil, fmt.Errorf("repairing installed update files: %w", err)
		}
	}
	var (
		up  *mygo.Update
		err error
	)
	if p.opts.CheckFn != nil {
		up, err = p.opts.CheckFn(ctx)
	} else {
		up, err = mygo.Updater.Check(ctx)
	}
	if err != nil || up == nil {
		return nil, err
	}
	version := strings.TrimPrefix(strings.TrimSpace(up.Version), "v")
	if version == "" {
		return nil, nil
	}
	pageURL := ""
	if base := strings.TrimSpace(p.opts.ReleaseURLBase); base != "" {
		pageURL = base + url.PathEscape(version)
	}
	installFn := p.opts.InstallFn
	if installFn == nil {
		installFn = func(ctx context.Context, u *mygo.Update, progress func(int64, int64)) error {
			return u.Install(ctx, progress)
		}
	}
	return &kitupdater.Candidate{
		Version: version,
		Notes:   up.Notes,
		PageURL: pageURL,
		Install: func(ctx context.Context, progress func(downloaded, total int64)) error {
			if p.opts.Repair != nil {
				if err := p.opts.Repair(ctx); err != nil {
					return fmt.Errorf("repairing installed update files: %w", err)
				}
			}
			if err := installFn(ctx, up, progress); err != nil {
				return err
			}
			if p.opts.Repair != nil {
				return p.opts.Repair(ctx)
			}
			return nil
		},
	}, nil
}

var confirmStartFn = func() { mygo.Updater.ConfirmStart() }

// ConfirmMinimizedStart confirms a healthy launch to mygo.Updater when an app
// starts minimized directly into the system tray. Because MyGo's rollback check
// normally waits for the first visible window or a clean quit, tray-only starts
// must confirm explicitly once the tray is ready.
func ConfirmMinimizedStart(minimized, trayReady bool) {
	if minimized && trayReady {
		confirmStartFn()
	}
}

// UpdateDisplayMeta supplies host-specific metadata and optional formatters
// when mapping a lite-kit/updater.Snapshot into lite-ui/updateui.State.
type UpdateDisplayMeta struct {
	AppName           string
	CurrentVersion    string
	Arch              string
	AutoCheck         bool
	AutoInstall       bool
	UnsupportedError  string
	FormatError       func(kitupdater.Snapshot) string
	FormatDownloading func(downloaded, total int64) string
}

// SnapshotToUIState converts a lite-kit/updater.Snapshot into a ready-to-render
// lite-ui/updateui.State, keeping the mapping uniform across lite-* apps.
func SnapshotToUIState(snap kitupdater.Snapshot, meta UpdateDisplayMeta) updateui.State {
	st := updateui.State{
		AppName:        meta.AppName,
		CurrentVersion: meta.CurrentVersion,
		Arch:           meta.Arch,
		AutoCheck:      meta.AutoCheck,
		AutoInstall:    meta.AutoInstall,
		RolledBack:     snap.RolledBack,
	}
	switch snap.State {
	case kitupdater.StateUnsupported:
		if snap.Manual && strings.TrimSpace(meta.UnsupportedError) != "" {
			st.Error = meta.UnsupportedError
		}
	case kitupdater.StateChecking:
		st.Checking = snap.Manual
	case kitupdater.StateUpToDate:
		st.UpToDate = true
	case kitupdater.StateAvailable:
		st.Available = true
		st.Version = snap.Version
		st.PageURL = snap.PageURL
		st.Kind = updateui.KindAvailable
	case kitupdater.StateDownloading:
		st.Available = true
		st.Version = snap.Version
		st.PageURL = snap.PageURL
		st.Kind = updateui.KindDownloading
		if meta.FormatDownloading != nil {
			st.Stage = meta.FormatDownloading(snap.Downloaded, snap.Total)
		}
	case kitupdater.StateReady:
		st.Available = true
		st.Version = snap.Version
		st.PageURL = snap.PageURL
		st.Kind = updateui.KindReady
	case kitupdater.StateWaiting:
		st.Available = true
		st.Version = snap.Version
		st.PageURL = snap.PageURL
		st.Kind = updateui.KindWaiting
	case kitupdater.StateError:
		if snap.Version != "" {
			st.Available = true
			st.Version = snap.Version
			st.PageURL = snap.PageURL
			st.Kind = updateui.KindAvailable
		}
		if meta.FormatError != nil {
			st.Error = meta.FormatError(snap)
		} else if snap.Err != nil {
			st.Error = snap.Err.Error()
		}
	}
	return st
}

// SyncUpdateSignals updates fine-grained progress and stage signals for
// updateui.Section without requiring a full settings page rebuild during
// download ticks.
func SyncUpdateSignals(
	snap kitupdater.Snapshot,
	progressSig *ui.Signal[float64],
	stageSig *ui.Signal[string],
	formatDownloading func(downloaded, total int64) string,
) {
	if progressSig != nil {
		switch snap.State {
		case kitupdater.StateDownloading:
			if snap.Total > 0 {
				r := float64(snap.Downloaded) / float64(snap.Total)
				if r < 0 {
					r = 0
				}
				if r > 1 {
					r = 1
				}
				progressSig.Set(r)
			} else if snap.Progress >= 0 {
				progressSig.Set(min(max(snap.Progress, 0), 1))
			} else {
				progressSig.Set(-1)
			}
		case kitupdater.StateReady, kitupdater.StateWaiting:
			progressSig.Set(1)
		default:
			progressSig.Set(-1)
		}
	}
	if stageSig != nil {
		if snap.State == kitupdater.StateDownloading && formatDownloading != nil {
			stageSig.Set(formatDownloading(snap.Downloaded, snap.Total))
		} else {
			stageSig.Set("")
		}
	}
}
