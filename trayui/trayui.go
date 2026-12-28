// Package trayui renders the shared Arc-style tray panel used by the lite-*
// desktop apps: a compact glass panel opened from the notification-area icon.
//
// An app supplies a snapshot builder (Panel) and, where it needs one, the
// theme tokens and interface font. The same snapshot also builds the native
// tray menu on Linux, where panels do not report clicks or icon bounds.
package trayui

import (
	"runtime"

	kitplatform "github.com/11ximi/lite-kit/platform"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/11ximi/lite-ui/components"
	"github.com/11ximi/lite-ui/icons"
	"github.com/11ximi/lite-ui/motion"
	"github.com/11ximi/lite-ui/tokens"
)

const (
	// DefaultWidth is the panel width in DIPs when Options.Width is unset.
	DefaultWidth = 300
	// DefaultMaxHeight bounds the panel height in DIPs when Options.MaxHeight is unset.
	DefaultMaxHeight = 520
)

// Panel is an immutable snapshot of what the tray panel shows.
type Panel struct {
	// AppName and AppIcon head the panel; AppIcon is a PNG image.
	AppName string
	AppIcon []byte
	// Status is the quiet second line under the app name (a tooltip summary).
	Status string
	// Media, when set, renders a now-playing card above the sections.
	Media *Media
	// Sections are groups of rows separated by hairlines.
	Sections []Section
}

// Section is a titled group of rows.
type Section struct {
	Title string
	Rows  []Row
}

// Row is one line of a section. A row with OnClick is an actionable row, one
// with Switch a toggle row, one with Buttons an information row carrying
// compact icon actions, and a bare row a disabled notice.
type Row struct {
	Key        string
	Icon       string // lite-ui/icons name
	Label      string
	Subtitle   string
	Hint       string // trailing text, such as a shortcut
	Checked    bool   // trailing check mark (or switch state when Switch is set)
	Switch     bool   // draw a switch reflecting Checked
	Disabled   bool
	Danger     bool
	Buttons    []RowButton
	OnClick    func()
	Accessible string // optional accessible name override
}

// RowButton is a compact trailing icon action on a row.
type RowButton struct {
	Key      string
	Icon     string
	Label    string // accessible name and tooltip
	Disabled bool
	Danger   bool
	OnClick  func()
}

// Media is the optional now-playing card.
type Media struct {
	Title, Subtitle string
	Playing         bool
	Empty           bool // no current track: the transport buttons are disabled

	PreviousLabel, PlayLabel, PauseLabel, NextLabel string
	OnPrevious, OnPlayPause, OnNext                 func()
}

// Options configures a Controller or View.
type Options struct {
	// Tokens resolves the Arc tokens; nil falls back to the system appearance.
	Tokens func(sysDark bool) tokens.Tokens
	// Font is the interface font stack applied to the panel.
	Font string
	// Width is the panel width in DIPs; 0 uses DefaultWidth.
	Width int
	// MaxHeight bounds the panel height in DIPs; 0 uses DefaultMaxHeight.
	MaxHeight int
}

func (o Options) normalized() Options {
	if o.Width <= 0 {
		o.Width = DefaultWidth
	}
	if o.MaxHeight <= 0 {
		o.MaxHeight = DefaultMaxHeight
	}
	return o
}

// View returns a MyGo view function that renders the panel build() returns. It
// reads the current theme and vibrancy of its window; tests can mount it with
// ui.NewTester without a tray icon.
func View(build func() Panel, opts Options) func() {
	return viewFn(build, opts.normalized(), nil)
}

func viewFn(build func() Panel, opts Options, closePanel func()) func() {
	return func() {
		c := ui.Current()
		type renderKey struct{ dark, vib bool }
		ui.DynamicOn(func() renderKey {
			return renderKey{dark: c.Theme().Dark, vib: c.Vibrancy().Get()}
		}, func(k renderKey) {
			d := tokens.ForMode("system", k.dark, "")
			if opts.Tokens != nil {
				d = opts.Tokens(k.dark)
			}
			tokens.ApplyTheme(c, d, opts.Font)
			c.Root().Style(s.Background(s.Transparent))

			var p Panel
			if build != nil {
				p = build()
			}
			renderPanel(d, p, opts, k.vib, closePanel)
		})
	}
}

// Controller owns the flyout anchored to a tray icon and opens or closes it.
type Controller struct {
	opts   Options
	tray   *mygo.Tray
	flyout *mygo.Window
	build  func() Panel
}

// New creates a Controller for tray. build is called each time the panel opens,
// so the snapshot always reflects current app state.
func New(tray *mygo.Tray, build func() Panel, opts Options) *Controller {
	return &Controller{tray: tray, build: build, opts: opts.normalized()}
}

// Tray returns the tray the controller anchors to.
func (c *Controller) Tray() *mygo.Tray { return c.tray }

// IsOpen reports whether the flyout is open.
func (c *Controller) IsOpen() bool { return c.flyout != nil }

// Open shows the panel anchored to the tray icon, keeping an open one.
func (c *Controller) Open() *mygo.Window {
	if c.flyout != nil {
		return c.flyout
	}
	if c.tray == nil || c.build == nil {
		return nil
	}
	vib := mygo.VibrancyNone
	if kitplatform.SupportsSystemMaterial() {
		vib = mygo.VibrancyAcrylic
	}
	w := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:         c.tray,
		Placement:    mygo.PlacementBottom,
		Gap:          6,
		FitContent:   true,
		MinWidth:     c.opts.Width,
		MaxWidth:     c.opts.Width + 32,
		MaxHeight:    c.opts.MaxHeight,
		Focusable:    true,
		Shadow:       true,
		Vibrancy:     vib,
		CornerRadius: 12,
		Content:      ui.View(viewFn(c.build, c.opts, c.Close)),
	})
	c.flyout = w
	w.OnClosed(func() {
		if c.flyout == w {
			c.flyout = nil
		}
	})
	return w
}

// Toggle opens the panel, or closes it when it is open.
func (c *Controller) Toggle() {
	if c.flyout != nil {
		c.Close()
		return
	}
	c.Open()
}

// Close closes the open panel, if any.
func (c *Controller) Close() {
	if c.flyout != nil {
		f := c.flyout
		c.flyout = nil
		f.Close()
	}
}

// Menu builds the native tray menu from the current snapshot, for Linux panels
// that show a menu instead of reporting clicks and icon bounds.
func (c *Controller) Menu() *mygo.Menu {
	var p Panel
	if c.build != nil {
		p = c.build()
	}
	return Menu(p)
}

func renderPanel(d tokens.Tokens, p Panel, opts Options, vib bool, closePanel func()) {
	act := func(fn func()) func() {
		return func() {
			if closePanel != nil {
				closePanel()
			}
			if fn != nil {
				fn()
			}
		}
	}

	bg := d.Surface
	if vib {
		if d.Dark {
			bg = s.RGBA(d.Surface.R, d.Surface.G, d.Surface.B, 0.82)
		} else {
			bg = s.RGBA(d.Surface.R, d.Surface.G, d.Surface.B, 0.92)
		}
	}

	col := ui.Column().Key("trayui-panel").Style(
		s.Width(float32(opts.Width)), s.Gap(2),
		s.Padding(6, 6, 6, 6),
		s.Background(bg), s.Radius(12),
		s.BorderWidth(1), s.BorderColor(d.BorderSubtle),
		s.Overflow(s.Clip),
	)
	col.Children(func() {
		if p.AppName != "" || p.Status != "" || len(p.AppIcon) > 0 {
			renderHeader(d, p)
		}
		if p.Media != nil {
			renderMedia(d, p.Media, act)
		}
		if len(p.Sections) > 0 {
			scroll := ui.ScrollView().Key("trayui-sections").Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
			)
			scroll.Children(func() {
				for i, sec := range p.Sections {
					if i > 0 || p.AppName != "" || p.Media != nil {
						sectionDivider(d)
					}
					renderSection(d, i, sec, act)
				}
			})
		}
	})
}

func renderHeader(d tokens.Tokens, p Panel) {
	var img ui.ImageSource
	if len(p.AppIcon) > 0 {
		if src, err := ui.DecodeImage(p.AppIcon); err == nil {
			img = src
		}
	}
	ui.Row().Key("trayui-header").Style(
		s.Width(s.Fill), s.Padding(8, 8, 10, 8), s.Gap(10), s.Align(s.Center),
	).Children(func() {
		if img != nil {
			ui.Image(func() ui.ImageSource { return img }).Fit(ui.Cover).Style(
				s.Width(30), s.Height(30), s.Radius(8), s.NoShrink(true),
			)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			if p.AppName != "" {
				ui.Text(p.AppName).Style(
					s.FontSize(tokens.Scaled(14)), s.FontWeight(600),
					s.TextColor(d.Text), s.SingleLine(true),
				)
			}
			if p.Status != "" {
				ui.Text(p.Status).Style(
					s.FontSize(tokens.Scaled(tokens.MetaSize)),
					s.TextColor(d.Text3), s.SingleLine(true),
				)
			}
		})
	})
}

func renderMedia(d tokens.Tokens, m *Media, act func(func()) func()) {
	if m == nil {
		return
	}
	ui.Column().Key("trayui-media").Style(
		s.Width(s.Fill), s.Gap(8), s.Padding(10, 10, 10, 10),
		s.Radius(tokens.RowRadius),
		s.Background(d.WellBg), s.BorderWidth(1), s.BorderColor(d.BorderSubtle),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(1), s.MinWidth(0)).Children(func() {
			title := m.Title
			if title == "" {
				title = "—"
			}
			ui.Text(title).Style(
				s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(600),
				s.TextColor(d.Text), s.SingleLine(true),
			)
			if m.Subtitle != "" {
				ui.Text(m.Subtitle).Style(
					s.FontSize(tokens.Scaled(tokens.MetaSize)),
					s.TextColor(d.Text3), s.SingleLine(true),
				)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			transportButton(d, "previous", m.PreviousLabel, false, m.Empty, act(m.OnPrevious))
			playLabel := m.PlayLabel
			icon := "play"
			if m.Playing {
				playLabel = m.PauseLabel
				icon = "pause"
			}
			transportButton(d, icon, playLabel, true, m.Empty, act(m.OnPlayPause))
			transportButton(d, "next", m.NextLabel, false, m.Empty, act(m.OnNext))
		})
	})
}

func transportButton(d tokens.Tokens, iconName, label string, primary, disabled bool, onClick func()) {
	key := "trayui-media-" + iconName
	size := float32(34)
	if primary {
		size = 38
	}
	bg := d.Line1
	fg := d.Text2
	hoverBg := d.Line2
	if primary {
		bg, fg, hoverBg = d.AccentFill, d.OnAccent, d.AccentHover
	}
	if disabled {
		bg, fg, hoverBg = s.Transparent, d.Muted, s.Transparent
	}
	btn := ui.ButtonBase().Key(key).Label(label).Tooltip(label).
		Disabled(disabled).AccessDisabled(disabled).OnClick(onClick).
		Style(
			s.Width(size), s.Height(size), s.Radius(size/2),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.TextColor(fg),
			s.Hover(s.Background(hoverBg)),
			s.FocusVisible(s.BorderWidth(1), s.BorderColor(d.Accent)),
			motion.ColorOutTransition(),
		)
	btn.Children(func() {
		if svg := icons.Get(iconName); svg != nil {
			ui.Icon(svg).Style(s.FontSize(16), s.NoShrink(true))
		}
	})
	motion.ApplyPressScale(btn)
}

func sectionDivider(d tokens.Tokens) {
	ui.Box().Style(s.Width(s.Fill), s.Padding(3, 8), s.NoShrink(true)).Children(func() {
		ui.Divider().Style(s.Height(1), s.Width(s.Fill), s.Background(d.Line1))
	})
}

func renderSection(d tokens.Tokens, index int, sec Section, act func(func()) func()) {
	if sec.Title != "" {
		ui.Text(sec.Title).Style(
			s.Padding(6, 10, 2, 10), s.Width(s.Fill),
			s.FontSize(tokens.Scaled(tokens.CaptionSize)), s.FontWeight(600),
			s.TextColor(d.Text3), s.SingleLine(true),
		)
	}
	for i, row := range sec.Rows {
		key := row.Key
		if key == "" {
			key = sectionKey(index, i)
		}
		renderRow(d, key, row, act)
	}
}

func sectionKey(section, row int) string {
	return "trayui-row-" + itoa(section) + "-" + itoa(row)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func renderRow(d tokens.Tokens, key string, row Row, act func(func()) func()) {
	labelColor := d.Text
	subColor := d.Text3
	iconColor := d.Text2
	if row.Danger {
		labelColor, iconColor = d.Danger, d.Danger
	}
	if row.Disabled {
		labelColor, subColor, iconColor = d.Muted, d.Muted, d.Muted
	}

	accessible := row.Accessible
	if accessible == "" {
		accessible = row.Label
	}
	if row.Subtitle != "" {
		accessible += " · " + row.Subtitle
	}

	rowEl := ui.Row().Key("row-"+key).Style(
		s.Width(s.Fill), s.MinHeight(36), s.Padding(2, 4),
		s.Gap(4), s.Align(s.Center), s.NoShrink(true),
	)
	rowEl.Children(func() {
		mainAttrs := []s.Attr{
			s.Direction(s.Horizontal), s.Grow(1), s.MinWidth(0),
			s.Padding(6, 8), s.Gap(8), s.Align(s.Center),
			s.Radius(tokens.ControlRadius),
		}
		var main ui.Element
		if row.OnClick != nil && !row.Disabled {
			main = ui.ButtonBase().Key(key).Label(accessible).Disabled(false).
				OnClick(act(row.OnClick)).
				Style(append(mainAttrs,
					s.Background(s.Transparent),
					s.Hover(s.Background(d.HoverSurface)),
					s.Pressed(s.Background(d.PressedSurface)),
					s.FocusVisible(s.BorderWidth(1), s.BorderColor(d.Accent)),
					motion.ColorOutTransition(),
				)...)
		} else {
			main = ui.Box().Style(mainAttrs...)
		}
		main.Children(func() {
			if row.Icon != "" {
				if svg := icons.Get(row.Icon); svg != nil {
					ui.Icon(svg).Style(
						s.FontSize(16), s.TextColor(iconColor), s.NoShrink(true),
					)
				}
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(row.Label).Style(
					s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500),
					s.TextColor(labelColor), s.SingleLine(true),
				)
				if row.Subtitle != "" {
					ui.Text(row.Subtitle).Style(
						s.FontSize(tokens.Scaled(tokens.MetaSize)),
						s.TextColor(subColor), s.SingleLine(true),
					)
				}
			})
		})

		if row.Switch {
			sig := ui.NewSignal(row.Checked)
			sw := ui.Switch(sig, "").Key(key + "-switch").Label(accessible).
				Disabled(row.Disabled).AccessDisabled(row.Disabled).
				Style(s.NoShrink(true))
			sw.OnChange(func() {
				if !row.Disabled && row.OnClick != nil {
					act(row.OnClick)()
				}
			})
		} else if row.Checked {
			if svg := icons.Get("check"); svg != nil {
				ui.Icon(svg).Style(
					s.FontSize(15), s.TextColor(d.Accent),
					s.Margin(0, 6, 0, 0), s.NoShrink(true),
				)
			}
		}
		if row.Hint != "" {
			ui.Text(row.Hint).Style(
				s.FontSize(tokens.Scaled(tokens.CaptionSize)), s.TextColor(d.Text3),
				s.Padding(0, 6, 0, 0), s.NoShrink(true),
			)
		}
		for _, b := range row.Buttons {
			var btn ui.Element
			if b.Danger {
				btn = components.DangerIconButton(d, b.Label, b.Icon)
			} else {
				btn = components.IconButton(d, b.Label, b.Icon)
			}
			if b.Key != "" {
				btn.Key(key + "-" + b.Key)
			}
			btn.Disabled(b.Disabled).AccessDisabled(b.Disabled)
			btn.OnClick(act(b.OnClick))
		}
	})
}

// SupportsFlyout reports whether this platform reports tray clicks and icon
// bounds, so the Arc panel can open directly from a click. On Linux the native
// menu built from the same snapshot is used instead.
func SupportsFlyout() bool { return runtime.GOOS != "linux" }
