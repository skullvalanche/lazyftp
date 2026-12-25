package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	doubleClickWithin = 500 * time.Millisecond
	wheelRows         = 3
)

// rowClick is the last left click on a file row, kept to recognise a second one.
type rowClick struct {
	panel focus
	path  string
	name  string
	at    time.Time
}

// dialogOpen reports whether something drawn over the panes owns the input.
func (a App) dialogOpen() bool {
	return a.quit != nil || a.pending != nil || a.hostKey != nil || len(a.conflicts) > 0 ||
		a.helpOpen || a.fileInfoOpen || a.cancelling != nil || a.enqueueing != nil ||
		a.local.promptOpen() || a.remote.promptOpen()
}

// paneAt is the pane drawn at a screen position, and the line its top border is
// on. It mirrors the layout in render.
func (a App) paneAt(x, y int) (pane focus, top int, ok bool) {
	statusH, panelH, bottomH := a.heights()
	bottom := statusH + panelH
	switch {
	case y < statusH:
		return 0, 0, false
	case y < bottom:
		// The narrow layout draws only one file panel.
		right := a.narrow() && a.focus == focusRemote || !a.narrow() && x >= a.panelWidth()
		if right {
			return focusRemote, statusH, true
		}
		return focusLocal, statusH, true
	case a.narrow():
		if y < bottom+a.bottomPanelHeight(bottomH) {
			return focusProcesses, bottom, true
		}
		return focusLog, bottom, true
	}
	if w, _ := a.bottomWidths(); x < w {
		return focusProcesses, bottom, true
	}
	return focusLog, bottom, true
}

func (a *App) filePanel(pane focus) *Panel {
	switch pane {
	case focusLocal:
		return &a.local
	case focusRemote:
		return &a.remote
	}
	return nil
}

func (a App) handleClick(m tea.Mouse) (tea.Model, tea.Cmd) {
	if m.Button != tea.MouseLeft {
		return a, nil
	}
	// A terminal too small to draw the dialog has no buttons to hit.
	if view, buttons, ok := a.activeDialog(); ok && !a.tooSmall() {
		if b, hit := a.buttonAt(view, buttons, m.X, m.Y); hit {
			return a.press(b)
		}
	}
	if b, hit := a.statusButtonAt(m.X, m.Y); hit {
		return a.press(b)
	}
	if a.dialogOpen() {
		return a, nil
	}
	if next, cmd, handled := a.handleMenuClick(m); handled {
		next.lastClick = rowClick{}
		return next, cmd
	}
	// The connection dialog is a floating overlay: a click inside it picks the
	// field under the pointer; the dialog itself keeps the focus anywhere else.
	if a.focus == focusConnectionBar {
		if a.connBar.mode == modeForm {
			a.connBar = a.connBar.focusFieldAt(m.X, m.Y, a.width, a.height)
		}
		return a, nil
	}
	// A press on a divider starts a drag; the divider follows the pointer
	// while the button is held, and a plain click changes nothing.
	if k := a.dividerAt(m.X, m.Y); k != dragNone {
		a.lastClick = rowClick{}
		return a.startDrag(k, m.X, m.Y), nil
	}
	pane, top, ok := a.paneAt(m.X, m.Y)
	if !ok {
		return a, nil
	}
	a.focus = pane

	last := a.lastClick
	a.lastClick = rowClick{}
	p := a.filePanel(pane)
	if p == nil || p.prompting() || a.tooSmall() {
		return a, nil
	}
	// The sort label on the path line drives the sort: the column name
	// cycles it, as "s" does, and the arrow reverses it, as "S" does.
	if flip, hit := a.sortIndicatorAt(p, pane, m.X, m.Y, top); hit {
		var cmd tea.Cmd
		if flip {
			*p, cmd = p.flipSort()
		} else {
			*p, cmd = p.nextSort()
		}
		return a, cmd
	}
	index, parent, ok := p.rowAt(m.Y - top)
	if !ok {
		return a, nil
	}
	name := ".."
	if !parent {
		p.list.Select(index)
		item, isFile := p.list.SelectedItem().(fileItem)
		if !isFile {
			return a, nil
		}
		name = item.file.Name
	}

	now := time.Now()
	if last.panel != pane || last.path != p.path || last.name != name || now.Sub(last.at) > doubleClickWithin {
		a.lastClick = rowClick{panel: pane, path: p.path, name: name, at: now}
		return a, nil
	}
	if parent {
		return a, p.goUp()
	}
	return a, p.open(true)
}

// sortIndicatorAt reports whether a screen position is on a file pane's sort
// label, the "Name ▲" at the right end of its path line, and whether it is on
// the arrow rather than the column name.
func (a App) sortIndicatorAt(p *Panel, pane focus, x, y, top int) (flip, ok bool) {
	localW, remoteW := a.panelWidths()
	x0, width := 0, localW
	if pane == focusRemote && !a.narrow() {
		x0, width = localW, remoteW
	}
	return p.sortIndicatorHit(x-x0, y-top, width)
}

// handleWheel scrolls the pane under the pointer, leaving the focus where it is.
func (a App) handleWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	if a.helpOpen && a.quit == nil && a.hostKey == nil && !a.tooSmall() {
		_, panelH, bottomH := a.heights()
		switch msg.Button {
		case tea.MouseWheelUp:
			a.helpOffset -= wheelRows
		case tea.MouseWheelDown:
			a.helpOffset += wheelRows
		}
		a.helpOffset = max(0, min(a.helpOffset, helpScrollMax(a.width, panelH+bottomH)))
		return a, nil
	}
	if a.dialogOpen() || a.focus == focusConnectionBar || a.tooSmall() || a.menu.open {
		return a, nil
	}
	delta := 0
	switch msg.Button {
	case tea.MouseWheelUp:
		delta = -wheelRows
	case tea.MouseWheelDown:
		delta = wheelRows
	}
	pane, _, ok := a.paneAt(msg.X, msg.Y)
	if !ok || delta == 0 {
		return a, nil
	}
	var cmd tea.Cmd
	switch pane {
	case focusLog:
		a.log, cmd = a.log.UpdateFocused(msg)
	case focusProcesses:
		a.processes, cmd = a.processes.UpdateFocused(msg)
	default:
		if p := a.filePanel(pane); !p.prompting() {
			*p = p.moveCursor(delta)
		}
	}
	return a, cmd
}
