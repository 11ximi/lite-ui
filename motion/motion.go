// Package motion defines canonical Arc easing curves, springs, and reusable
// MyGo 1.0 transitions that respect the user's ReduceMotion preference.
package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	EaseStandard = ui.CubicBezier(0.2, 0.7, 0.2, 1)
	EaseOut      = ui.CubicBezier(0.16, 1, 0.3, 1)

	SpringSmooth = ui.Smooth
	SpringSnappy = ui.Snappy
	SpringSwitch = ui.Animation{Spring: ui.SpringOptions{Duration: 350 * time.Millisecond, Bounce: 0.15}}

	AnimHoverIn  = ui.Animation{Duration: 0, NonMotion: true}
	AnimHoverOut = ui.Animation{Duration: 150 * time.Millisecond, Ease: EaseStandard, NonMotion: true}
	AnimColorOut = ui.Animation{Duration: 250 * time.Millisecond, Ease: EaseOut, NonMotion: true, Oklab: true}
	AnimPressIn  = ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseOut}
	AnimPressOut = ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseOut}

	hoverOutTransitionAttr = ui.Animate(&ui.Transition{Animation: AnimHoverOut, Colors: true})
	colorOutTransitionAttr = ui.Animate(&ui.Transition{Animation: AnimColorOut, Colors: true})

	pressScaleAttrNormal  = s.Of(s.Pressed(s.Scale(0.97)), ui.Animate(&ui.Transition{Animation: AnimPressIn, Pose: true}))
	pressScaleAttrReduced = ui.Animate(&ui.Transition{Animation: AnimPressIn, Pose: true})

	modalTransitionAttr = s.Of(TransitionAttrs(
		ui.Animation{Duration: 260 * time.Millisecond, Ease: EaseOut}, 130*time.Millisecond,
		[]s.Attr{s.Y(10), s.Scale(0.98), s.Opacity(0)},
		[]s.Attr{s.Opacity(0), s.Blur(2)},
	)...)
	paletteTransitionAttr = s.Of(TransitionAttrs(
		ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut}, 110*time.Millisecond,
		[]s.Attr{s.Y(-8), s.Scale(0.98), s.Opacity(0)},
		[]s.Attr{s.Y(-4), s.Opacity(0)},
	)...)
	drawerTransitionAttr = s.Of(TransitionAttrs(
		ui.Animation{Duration: 260 * time.Millisecond, Ease: EaseOut}, 140*time.Millisecond,
		[]s.Attr{s.Y(18), s.Scale(0.985), s.Opacity(0)},
		[]s.Attr{s.Y(10), s.Opacity(0)},
	)...)
	sidebarHoverTransitionAttr = s.Of(TransitionAttrs(
		ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut}, 130*time.Millisecond,
		[]s.Attr{s.X(-16), s.Opacity(0)},
		[]s.Attr{s.X(-10), s.Opacity(0)},
	)...)
	backdropTransitionAttr = s.Of(TransitionAttrs(
		ui.Animation{Duration: 180 * time.Millisecond, Ease: EaseStandard}, 140*time.Millisecond,
		[]s.Attr{s.Opacity(0)}, []s.Attr{s.Opacity(0)},
	)...)
	errorBannerTransitionAttr = s.Of(TransitionAttrs(
		ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseOut}, 120*time.Millisecond,
		[]s.Attr{s.Y(-4), s.Opacity(0)}, []s.Attr{s.Opacity(0)},
	)...)
)

// TransitionAttrs builds reusable enter/exit transition style attributes.
func TransitionAttrs(a ui.Animation, exit time.Duration, enter, exitStyle []s.Attr) []s.Attr {
	tr := &ui.Transition{
		Animation: a, ExitDuration: exit, ExitEase: EaseStandard,
		Colors: true, Shadow: true, Radius: true, Opacity: true, Pose: true,
		Position: true, Size: true,
	}
	attrs := []s.Attr{ui.Animate(tr)}
	if len(enter) > 0 {
		attrs = append(attrs, s.Enter(enter...))
	}
	if len(exitStyle) > 0 {
		attrs = append(attrs, s.Exit(exitStyle...))
	}
	return attrs
}

// ApplyPressScale attaches 0.97 press-scale feedback unless ReduceMotion is active.
func ApplyPressScale(e ui.Element) {
	if c := ui.Current(); c != nil && ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
		e.Style(pressScaleAttrReduced)
		return
	}
	e.Style(pressScaleAttrNormal)
}

// HoverOutTransition returns the reusable 150ms non-motion color fade attribute.
func HoverOutTransition() s.Attr { return hoverOutTransitionAttr }

// ColorOutTransition returns the reusable 250ms Oklab non-motion color transition attribute.
func ColorOutTransition() s.Attr { return colorOutTransitionAttr }

// ModalTransition returns the enter/exit transition for centered modals.
func ModalTransition() s.Attr { return modalTransitionAttr }

// PaletteTransition returns the enter/exit transition for command palettes.
func PaletteTransition() s.Attr { return paletteTransitionAttr }

// DrawerTransition returns the enter/exit transition for slide-up drawers.
func DrawerTransition() s.Attr { return drawerTransitionAttr }

// SidebarHoverTransition returns the enter/exit transition for hover-revealed sidebars.
func SidebarHoverTransition() s.Attr { return sidebarHoverTransitionAttr }

// BackdropTransition returns the fade transition for modal backdrops.
func BackdropTransition() s.Attr { return backdropTransitionAttr }

// ErrorBannerTransition returns the subtle slide-down transition for error/info notices.
func ErrorBannerTransition() s.Attr { return errorBannerTransitionAttr }
