package setupui

import (
	"sync/atomic"

	kitplatform "github.com/11ximi/lite-kit/platform"
	kitsetup "github.com/11ximi/lite-kit/setup"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/tokens"
)

// RunWindow launches a native MyGo window hosting the unified setup UI and runs
// the application event loop until the window closes.
func RunWindow(cfg Config) error {
	if cfg.SystemDark == nil {
		cfg.SystemDark = mygo.Theme.IsDark
	}
	u := New(cfg)

	if cfg.AppName != "" {
		mygo.App.SetName(cfg.AppName)
	}
	switch cfg.Appearance {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}

	title := cfg.AppName + " Setup"
	if cfg.Options.Mode == kitsetup.ModeUninstall {
		title = "Uninstall " + cfg.AppName
	}

	mygo.App.WhenReady(func() {
		var alive atomic.Bool
		alive.Store(true)

		vib := mygo.VibrancyNone
		bg := ""
		if kitplatform.SupportsSystemMaterial() {
			vib = mygo.VibrancyAcrylic
			bg = "#00000000"
		}

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           title,
			TitleBarStyle:   mygo.TitleBarHidden,
			TitleBarHeight:  int(tokens.TitleBarHeight),
			Width:           DefaultWindowWidth,
			Height:          DefaultWindowHeight,
			MinWidth:        MinWindowWidth,
			MinHeight:       MinWindowHeight,
			Vibrancy:        vib,
			Transparent:     vib != mygo.VibrancyNone,
			BackgroundColor: bg,
			Content:         ui.View(u.View),
		})
		if len(cfg.WindowIcon) > 0 {
			_ = win.SetIcon(cfg.WindowIcon)
		}

		u.SetDispatch(func(fn func()) {
			if !alive.Load() {
				return
			}
			win.Update(func() {
				if alive.Load() {
					fn()
				}
			})
		})
		u.SetChooseDir(func(current string, apply func(string, error)) {
			pickerTitle := u.t("Choose Install Location")
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent:      win,
					Title:       pickerTitle,
					Directory:   true,
					DefaultPath: current,
				})
				picked := ""
				if len(paths) > 0 {
					picked = paths[0]
				}
				if !alive.Load() {
					return
				}
				win.Update(func() {
					if alive.Load() {
						apply(picked, err)
					}
				})
			}()
		})
		u.SetOnClose(func() {
			alive.Store(false)
			mygo.App.Quit()
		})
		win.OnClose(func(e *mygo.CloseEvent) {
			if u.PreventClose() {
				e.PreventDefault()
			}
		})
		win.OnClosed(func() {
			alive.Store(false)
			mygo.App.Quit()
		})
	})

	return mygo.App.Run()
}
