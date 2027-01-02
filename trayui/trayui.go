// Package trayui renders the shared Arc-style tray panel used by the lite-*
// desktop apps: a compact action menu opened from the notification-area
// icon. It deliberately keeps only the app's action rows, close to the density
// of a native notification-area menu, instead of chrome that repeats what the
// main window already shows.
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
	// DefaultWidth is the widest the panel may grow, in DIPs, when
	// Options.Width is unset. The window hugs its action rows up to this
	// bound, as a native notification-area menu does.
	DefaultWidth = 248
	// DefaultMinWidth is the narrowest the panel may shrink, in DIPs, when
	// Options.MinWidth is unset, so short action lists keep a comfortable
	// target and a steady look.
	DefaultMinWidth = 168
	// DefaultMaxHeight bounds the panel height in DIPs when Options.MaxHeight is unset.
	DefaultMaxHeight = 480
)

// Panel is an immutable snapshot of what the tray panel shows.
type Panel struct {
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

// FamilyLabels are the shared Lite-family row labels. Apps pass their own
// i18n strings so every app shows the same structure in every language.
type FamilyLabels struct {
	Show     string // e.g. "Show window"
	Settings string // e.g. "Settings…"
	Quit     string // e.g. "Quit"
}

// FamilyOptions configures the shared Lite-family tray skeleton: a "Show
// window" row, the app's own sections (Extra, in order), then "Settings…" and
// "Quit". Apps fill Extra with at most one or two high-frequency actions. A
// nil Settings omits the settings row for apps whose only window is Settings.
type FamilyOptions struct {
	Labels   FamilyLabels
	Show     func()
	Settings func()
	Quit     func()
	ShowHint string // optional trailing hint on the show row, e.g. a shortcut
	Extra    []Section
}

// FamilyPanel builds the standard Lite-family tray snapshot. Keeping the
// skeleton here makes every app share the same order, icons and row keys
// (show / settings / quit); apps only supply labels, callbacks and Extra.
func FamilyPanel(o FamilyOptions) Panel {
	sections := make([]Section, 0, 3+len(o.Extra))
	sections = append(sections, Section{Rows: []Row{
		{Key: "show", Icon: "window", Label: o.Labels.Show, Hint: o.ShowHint, OnClick: o.Show},
	}})
	sections = append(sections, o.Extra...)
	if o.Settings != nil {
		sections = append(sections, Section{Rows: []Row{
			{Key: "settings", Icon: "settings", Label: o.Labels.Settings, OnClick: o.Settings},
		}})
	}
	sections = append(sections, Section{Rows: []Row{
		{Key: "quit", Icon: "power", Label: o.Labels.Quit, OnClick: o.Quit},
	}})
	return Panel{Sections: sections}
}

// Options configures a Controller or View.
type Options struct {
	// Tokens resolves the Arc tokens; nil falls back to the system appearance.
	Tokens func(sysDark bool) tokens.Tokens
	// Font is the interface font stack applied to the panel.
	Font string
	// Width bounds the panel from above, in DIPs; 0 uses DefaultWidth.
	Width int
	// MinWidth bounds the panel from below, in DIPs; 0 uses
	// DefaultMinWidth.
	MinWidth int
	// MaxHeight bounds the panel height in DIPs; 0 uses DefaultMaxHeight.
	MaxHeight int
}

func (o Options) normalized() Options {
	if o.Width <= 0 {
		o.Width = DefaultWidth
	}
	if o.MinWidth <= 0 {
		o.MinWidth = DefaultMinWidth
	}
	if o.MinWidth > o.Width {
		o.MinWidth = o.Width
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
		MinWidth:     c.opts.MinWidth,
		MaxWidth:     c.opts.Width,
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
		s.Width(s.Fill), s.MinWidth(float32(opts.MinWidth)), s.MaxWidth(float32(opts.Width)),
		s.Gap(0), s.Padding(4, 4, 4, 4),
		s.Background(bg), s.Radius(12),
		s.BorderWidth(1), s.BorderColor(d.BorderSubtle),
		s.Overflow(s.Clip),
	)
	col.Children(func() {
		if len(p.Sections) > 0 {
			scroll := ui.ScrollView().Key("trayui-sections").Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
			)
			scroll.Children(func() {
				for i, sec := range p.Sections {
					if i > 0 {
						sectionDivider(d)
					}
					renderSection(d, i, sec, act)
				}
			})
		}
	})
}

func sectionDivider(d tokens.Tokens) {
	ui.Box().Style(s.Width(s.Fill), s.Padding(3, 4), s.NoShrink(true)).Children(func() {
		ui.Divider().Style(s.Height(1), s.Width(s.Fill), s.Background(d.Line1))
	})
}

func renderSection(d tokens.Tokens, index int, sec Section, act func(func()) func()) {
	if sec.Title != "" {
		ui.Text(sec.Title).Style(
			s.Padding(4, 7, 2, 7), s.Width(s.Fill),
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
		s.Width(s.Fill), s.MinHeight(28), s.Padding(0, 1),
		s.Align(s.Center), s.NoShrink(true),
	)
	rowEl.Children(func() {
		mainAttrs := []s.Attr{
			s.Direction(s.Horizontal), s.Grow(1), s.MinWidth(0),
			s.Padding(3, 6), s.Gap(6), s.Align(s.Center),
			s.Radius(tokens.ChipRadius),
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
			if svg := icons.Get(row.Icon); svg != nil {
				ui.Icon(svg).Style(
					s.FontSize(tokens.IconMd), s.TextColor(iconColor), s.NoShrink(true),
				)
			} else {
				// Keep the leading icon column even without an icon so labels
				// of icon and icon-less rows share one left edge.
				ui.Box().Style(s.Width(tokens.IconMd), s.Height(tokens.IconMd), s.NoShrink(true))
			}
			ui.Text(row.Label).Style(
				s.FontSize(tokens.Scaled(tokens.BodySize)), s.FontWeight(500),
				s.TextColor(labelColor), s.SingleLine(true),
				s.Grow(1), s.MinWidth(0),
			)
			if row.Subtitle != "" {
				ui.Text(row.Subtitle).Style(
					s.FontSize(tokens.Scaled(tokens.MetaSize)),
					s.TextColor(subColor), s.SingleLine(true),
				)
			}
			// The hint sits inside the row button so the hover/press surface
			// and click target span the whole row, hint included.
			if row.Hint != "" {
				ui.Text(row.Hint).Style(
					s.FontSize(tokens.Scaled(tokens.CaptionSize)), s.TextColor(d.Text3),
					s.Padding(0, 4, 0, 0), s.NoShrink(true),
				)
			}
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
					s.FontSize(tokens.IconSm), s.TextColor(d.Accent),
					s.Margin(0, 4, 0, 0), s.NoShrink(true),
				)
			}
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
