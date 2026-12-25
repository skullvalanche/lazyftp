package ui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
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
