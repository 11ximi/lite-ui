package appkit

import (
	"runtime"
	"strings"
	"time"

	kitplatform "github.com/11ximi/lite-kit/platform"
	"github.com/egoist/mygo"

	"github.com/11ximi/lite-ui/tokens"
)

// ApplyThemeSource maps a persisted theme mode ("system", "light", or "dark")
// to mygo.Theme.SetSource.
func ApplyThemeSource(mode string) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// WindowVibrancy resolves the MyGo window vibrancy mode for a lite-* window
// material setting ("glass", "transparent", "opaque") and host OS capability.
func WindowVibrancy(mode string, supportsSystemMaterial bool) mygo.Vibrancy {
	if tokens.NormalizeMaterial(mode) == tokens.MaterialGlass && supportsSystemMaterial {
		return mygo.VibrancyGlass
	}
	return mygo.VibrancyNone
}

// WindowBackground resolves the native MyGo window background color string for
// a material mode. Returns "#00000000" when a translucent/transparent window
// surface is active, or "" for opaque windows.
func WindowBackground(mode string, allowTransparent, supportsSystemMaterial bool) string {
	m := tokens.NormalizeMaterial(mode)
	if allowTransparent && (m == tokens.MaterialTransparent || (m == tokens.MaterialGlass && supportsSystemMaterial)) {
		return "#00000000"
	}
	return ""
}

// ApplyWindowMaterial updates a live MyGo window's vibrancy and background
// color to match mode on the current host OS.
func ApplyWindowMaterial(win *mygo.Window, mode string) {
	if win == nil {
		return
	}
	sysMat := kitplatform.SupportsSystemMaterial()
	win.SetVibrancy(WindowVibrancy(mode, sysMat))
	win.SetBackgroundColor(WindowBackground(mode, runtime.GOOS != "linux", sysMat))
}

// NewWindowIdleTrimmer creates a debounced lite-kit/platform.IdleTrimmer wired
// to a MyGo window so Go heap and OS working-set memory are reclaimed shortly
// after the window hides or minimizes to tray.
func NewWindowIdleTrimmer(win *mygo.Window, alive func() bool, delay time.Duration) *kitplatform.IdleTrimmer {
	return kitplatform.NewIdleTrimmer(delay, func() bool {
		if win == nil {
			return false
		}
		if alive != nil && !alive() {
			return false
		}
		return !win.IsVisible() || win.IsMinimized()
	})
}
