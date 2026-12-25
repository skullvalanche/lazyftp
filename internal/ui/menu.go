package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type menuItem struct {
	label   string
	keys    key.Binding // zero value: no shortcut shown
	enabled bool
	checked bool
	run     func(App) (App, tea.Cmd)
}

type menu struct {
	title string
	items []menuItem
}

var menuTitles = []string{"File", "Selection", "Transfer", "View", "Help"}

const connMenuTitle = "Connection"

// connMenu is true while the connection form is on screen. It then has a menu
// of its own, ahead of the others and the only one usable.
func (a App) connMenu() bool {
	return a.focus == focusConnectionBar && a.connBar.mode == modeForm
}

// barTitles are the titles drawn on the menu bar, and usableTitles those of
// them that open.
func (a App) barTitles() []string {
	if a.connMenu() {
		return append([]string{connMenuTitle}, menuTitles...)
	}
	return menuTitles
}

func (a App) usableTitles() []string {
	if a.connMenu() {
		return a.barTitles()[:1]
	}
	return menuTitles
}

// pressKey runs a menu item through the key's own handler.
func pressKey(b key.Binding) func(App) (App, tea.Cmd) {
	return func(a App) (App, tea.Cmd) {
		next, cmd := a.Update(keyPress(b.Keys()[0]))
		return next.(App), cmd
	}
}

var keyListFilter = key.NewBinding(key.WithKeys("/"))

// onPanelItem runs a panel action on whichever panel has the focus then.
func onPanelItem(f func(Panel) (Panel, tea.Cmd)) func(App) (App, tea.Cmd) {
	return func(a App) (App, tea.Cmd) { return a.onPanel(f) }
}

func only(f func(App) App) func(App) (App, tea.Cmd) {
	return func(a App) (App, tea.Cmd) { return f(a), nil }
}

// menus is rebuilt from the current state on every use, so what is greyed out
// cannot go stale. An item is disabled when its key would silently do nothing;
// where the key logs why it cannot act, the item does the same.
func (a App) menus() []menu {
	if a.connMenu() {
		c := a.connBar
		return []menu{{connMenuTitle, []menuItem{
			{label: "Connect", keys: keySubmit, enabled: true, run: pressKey(keySubmit)},
			{label: "Favorites…", keys: keyFavorites, enabled: len(c.favorites)+len(c.sshHosts) > 0, run: pressKey(keyFavorites)},
			{label: "Recent…", keys: keyHistory, enabled: len(c.recent) > 0, run: pressKey(keyHistory)},
			{label: "Save…", keys: keySaveFavorite, enabled: c.inputs[fieldHost].Value() != "", run: pressKey(keySaveFavorite)},
			{label: "Close", keys: keyEsc, enabled: true, run: pressKey(keyEsc)},
		}}}
	}

	// p stands in for "no file panel has the focus" when it is empty.
	var p Panel
	focused := a.focusedPanel()
	hasPanel := focused != nil
	if hasPanel {
		p = *focused
	}
	_, hasFile := p.list.SelectedItem().(fileItem)
	selected := hasPanel && len(p.selectedFiles()) > 0

	view := []menuItem{
		{label: "Show hidden files", keys: keyToggleHidden, enabled: hasPanel, checked: p.showHidden, run: onPanelItem(Panel.toggleHidden)},
	}
	for _, column := range []sortColumn{sortByName, sortBySize, sortByDate} {
		view = append(view, menuItem{
			label: "Sort by " + column.String(), enabled: hasPanel, checked: hasPanel && p.sortBy == column,
			run: onPanelItem(func(p Panel) (Panel, tea.Cmd) { return p.setSort(column) }),
		})
	}
	view = append(view,
		menuItem{label: "Reverse order", keys: keySortFlip, enabled: hasPanel, checked: p.sortDesc, run: onPanelItem(Panel.flipSort)},
		menuItem{label: "Filter…", keys: keyListFilter, enabled: hasPanel, run: onPanelItem(Panel.startFilter)},
		menuItem{label: "Go to path…", keys: keyJump, enabled: hasPanel, run: onPanelItem(Panel.startJump)},
		menuItem{label: "Refresh", keys: keyRefresh, enabled: hasPanel, run: onPanelItem(Panel.refresh)},
	)
	if a.narrow() {
		label, other := "Show Remote panel", focusRemote
		if a.focus == focusRemote {
			label, other = "Show Local panel", focusLocal
		}
		view = append(view, menuItem{label: label, keys: keySwitch, enabled: hasPanel,
			run: only(func(a App) App { a.focus = other; return a })})
	}

	return []menu{
		{menuTitles[0], []menuItem{
			{label: "Connect…", keys: keyConnect, enabled: true, run: only(App.openConnect)},
			{label: "Disconnect", keys: keyDisconnect, enabled: a.connected, run: App.handleDisconnect},
			{label: "Favorites…", enabled: len(a.connBar.favorites)+len(a.connBar.sshHosts) > 0, run: only(App.openFavorites)},
			{label: "Recent…", enabled: len(a.connBar.recent) > 0, run: only(App.openRecent)},
			{label: "Quit", keys: keyQuit, enabled: true, run: App.askToQuit},
		}},
		{menuTitles[1], []menuItem{
			{label: "Open", keys: keyOpen, enabled: hasFile, run: func(a App) (App, tea.Cmd) {
				return a, a.filePanel(a.focus).open(true)
			}},
			{label: "Go to parent", keys: keyUp, enabled: hasPanel && p.hasParent(), run: func(a App) (App, tea.Cmd) {
				return a, a.filePanel(a.focus).goUp()
			}},
			{label: "Mark/Unmark", keys: keyMark, enabled: hasFile, run: onPanelItem(Panel.toggleMark)},
			{label: "New folder…", keys: keyMkdir, enabled: hasPanel, run: onPanelItem(Panel.startMkdir)},
			{label: "Rename…", keys: keyRename, enabled: hasFile, run: onPanelItem(Panel.startRename)},
			{label: "Delete…", keys: keyDelete, enabled: selected, run: onPanelItem(Panel.startDelete)},
			{label: "Permissions…", keys: keyChmod, enabled: hasPanel && !p.local && (!p.canChmod || hasFile), run: onPanelItem(Panel.startChmod)},
		}},
		{menuTitles[2], []menuItem{
			{label: "Transfer selected", keys: keyTransfer, enabled: selected, run: onPanelItem(Panel.transferSelected)},
			{label: "Upload marked", keys: keyUpload, enabled: true, run: func(a App) (App, tea.Cmd) {
				return a.handleDirectTransfer("Local", a.local.markedFiles())
			}},
			{label: "Download marked", keys: keyDownload, enabled: true, run: func(a App) (App, tea.Cmd) {
				return a.handleDirectTransfer("Remote", a.remote.markedFiles())
			}},
			{label: "Cancel transfers…", keys: keyCancelTransfers, enabled: a.manager != nil && len(a.manager.Jobs()) > 0, run: only(App.openCancelDialog)},
		}},
		{menuTitles[3], view},
		{menuTitles[4], []menuItem{
			{label: "Keyboard shortcuts", keys: keyHelp, enabled: true, run: only(App.showHelp)},
		}},
	}
}

// menuState is which dropdown is open and the item under the cursor.
type menuState struct {
	open        bool
	index, item int
}

// menuAvailable is false while something else is waiting for an answer.
func (a App) menuAvailable() bool {
	if a.dialogOpen() || a.tooSmall() {
		return false
	}
	if a.focus == focusConnectionBar {
		return a.connMenu()
	}
	return !a.local.prompting() && !a.remote.prompting()
}

func (a App) openMenu(i int) App {
	a.menu = menuState{open: true, index: i, item: -1}
	return a.stepMenuItem(1)
}

// stepMenuItem moves to the next enabled item in direction step, wrapping.
func (a App) stepMenuItem(step int) App {
	items := a.menus()[a.menu.index].items
	at := a.menu.item
	for range items {
		at = (at + step + len(items)) % len(items)
		if items[at].enabled {
			a.menu.item = at
			break
		}
	}
	return a
}

func (a App) runMenuItem(i int) (App, tea.Cmd) {
	items := a.menus()[a.menu.index].items
	if i < 0 || i >= len(items) || !items[i].enabled {
		return a, nil
	}
	a.menu = menuState{}
	return items[i].run(a)
}

func (a App) handleMenuKey(msg tea.KeyPressMsg) (App, tea.Cmd) {
	switch msg.String() {
	case "up":
		return a.stepMenuItem(-1), nil
	case "down":
		return a.stepMenuItem(1), nil
	case "left":
		n := len(a.usableTitles())
		return a.openMenu((a.menu.index - 1 + n) % n), nil
	case "right":
		return a.openMenu((a.menu.index + 1) % len(a.usableTitles())), nil
	case "enter":
		return a.runMenuItem(a.menu.item)
	case "esc":
		a.menu = menuState{}
	}
	if key.Matches(msg, keyMenu) {
		a.menu = menuState{}
	}
	return a, nil
}

// menuTitleX is the column title i starts at on the menu bar.
func (a App) menuTitleX(i int) int {
	// Each title is a button with a space either side, one apart.
	x := 2
	for _, title := range a.barTitles()[:i] {
		x += len(title) + 3
	}
	return x
}

// dropdownView is the open menu and the column its box starts at. Its top
// border is on line 1, so item i is on line 2+i.
func (a App) dropdownView() (view string, x int) {
	items := a.menus()[a.menu.index].items

	labelW, keyW := 0, 0
	keys := make([]string, len(items))
	for i, it := range items {
		if bound := it.keys.Keys(); len(bound) > 0 {
			keys[i] = bound[0]
		}
		labelW = max(labelW, lipgloss.Width(it.label))
		keyW = max(keyW, lipgloss.Width(keys[i]))
	}

	rows := make([]string, len(items))
	for i, it := range items {
		mark := " "
		if it.checked {
			mark = "✓"
		}
		row := fmt.Sprintf(" %s %s%s  %s%s ", mark,
			it.label, strings.Repeat(" ", labelW-lipgloss.Width(it.label)),
			strings.Repeat(" ", keyW-lipgloss.Width(keys[i])), keys[i])
		style := lipgloss.NewStyle().Foreground(colorPrimary)
		switch {
		case !it.enabled:
			style = style.Foreground(colorMuted).Faint(true)
		case i == a.menu.item:
			style = style.Reverse(true)
		}
		rows[i] = style.Render(row)
	}

	view = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorAccent).
		Render(strings.Join(rows, "\n"))
	return view, max(0, min(a.menuTitleX(a.menu.index)-1, a.width-lipgloss.Width(view)))
}

// handleMenuClick takes the clicks that belong to the menus: on a title, or
// anywhere while a dropdown is open.
func (a App) handleMenuClick(m tea.Mouse) (App, tea.Cmd, bool) {
	if !a.menuAvailable() {
		return a, nil, false
	}
	if m.Y == 0 {
		for i, title := range a.usableTitles() {
			if x := a.menuTitleX(i); m.X >= x-1 && m.X <= x+len(title) {
				if a.menu.open && a.menu.index == i {
					a.menu = menuState{}
					return a, nil, true
				}
				return a.openMenu(i), nil, true
			}
		}
	}
	if !a.menu.open {
		return a, nil, false
	}
	view, x := a.dropdownView()
	if m.X >= x && m.X < x+lipgloss.Width(view) && m.Y >= 1 && m.Y < 1+lipgloss.Height(view) {
		a, cmd := a.runMenuItem(m.Y - 2)
		return a, cmd, true
	}
	a.menu = menuState{}
	return a, nil, true
}
