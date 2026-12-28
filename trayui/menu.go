package trayui

import "github.com/egoist/mygo"

// Menu builds the native tray menu from a panel snapshot. It is the Linux
// fallback (and an accessible equivalent) of the Arc panel: rows with buttons
// become submenus carrying those actions, switches and checked rows become
// checkboxes, and sections separate with dividers.
func Menu(p Panel) *mygo.Menu {
	items := make([]*mygo.MenuItem, 0, 8)
	if p.AppName != "" || p.Status != "" {
		label := p.AppName
		if p.Status != "" {
			if label != "" {
				label += " · "
			}
			label += p.Status
		}
		items = append(items, &mygo.MenuItem{ID: "trayui-header", Label: label, Disabled: true})
	}
	if m := p.Media; m != nil {
		title := m.Title
		if title == "" {
			title = "—"
		}
		if m.Subtitle != "" {
			title += " — " + m.Subtitle
		}
		items = append(items, &mygo.MenuItem{ID: "trayui-media-title", Label: title, Disabled: true})
		play := m.PlayLabel
		if m.Playing && m.PauseLabel != "" {
			play = m.PauseLabel
		}
		media := []*mygo.MenuItem{
			{ID: "trayui-media-previous", Label: m.PreviousLabel, Disabled: m.Empty || m.OnPrevious == nil, Click: menuClick(m.OnPrevious)},
			{ID: "trayui-media-play", Label: play, Disabled: m.Empty || m.OnPlayPause == nil, Click: menuClick(m.OnPlayPause)},
			{ID: "trayui-media-next", Label: m.NextLabel, Disabled: m.Empty || m.OnNext == nil, Click: menuClick(m.OnNext)},
		}
		items = append(items, media...)
	}
	for i, sec := range p.Sections {
		if len(items) > 0 && i >= 0 {
			items = append(items, mygo.Separator())
		}
		if sec.Title != "" {
			items = append(items, &mygo.MenuItem{Label: sec.Title, Disabled: true})
		}
		for j, row := range sec.Rows {
			key := row.Key
			if key == "" {
				key = sectionKey(i, j)
			}
			items = append(items, rowMenuItems(row, key)...)
		}
	}
	return mygo.NewMenu(items)
}

func menuClick(fn func()) func(*mygo.MenuItem, *mygo.Window) {
	if fn == nil {
		return nil
	}
	return func(*mygo.MenuItem, *mygo.Window) { fn() }
}

func rowMenuItems(row Row, key string) []*mygo.MenuItem {
	label := row.Label
	if row.Subtitle != "" {
		label += " · " + row.Subtitle
	}
	if len(row.Buttons) > 0 {
		sub := make([]*mygo.MenuItem, 0, len(row.Buttons)+1)
		if row.OnClick != nil {
			actionLabel := row.Subtitle
			if actionLabel == "" {
				actionLabel = row.Label
			}
			sub = append(sub, &mygo.MenuItem{Label: actionLabel, Disabled: row.Disabled, Click: menuClick(row.OnClick)})
		}
		for _, b := range row.Buttons {
			sub = append(sub, &mygo.MenuItem{Label: b.Label, Disabled: b.Disabled, Click: menuClick(b.OnClick)})
		}
		return []*mygo.MenuItem{{ID: key, Label: label, Submenu: sub}}
	}
	item := &mygo.MenuItem{
		ID:       key,
		Label:    label,
		Disabled: row.Disabled || row.OnClick == nil,
		Click:    menuClick(row.OnClick),
	}
	if row.Switch || row.Checked {
		item.Type = mygo.MenuItemCheckbox
		item.Checked = row.Checked
	}
	return []*mygo.MenuItem{item}
}
