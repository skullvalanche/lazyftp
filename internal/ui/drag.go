package ui

import (
	tea "charm.land/bubbletea/v2"
)

// split holds the dividers the user dragged, as a fraction of the space each
// one divides. Zero means the automatic default. It lives only in memory, so
// a restart goes back to the defaults.
type split struct {
	col       float64 // Local's share of the width, in the wide layout
	bottomCol float64 // Processes' share of the width, beside Log in the wide layout
	row       float64 // the file panes' share of the height
	proc      float64 // Processes' share of the bottom area, in the narrow layout
}

type dragKind int

const (
	dragNone       dragKind = iota
	dragColumns             // divider between Local and Remote
	dragBottomCols          // divider between Processes and Log, in the wide layout
	dragRows                // divider between the file panes and the bottom panes
	dragStacked             // divider between Processes and Log, in the narrow layout
)

// dragState is a divider being dragged. off is the pointer's place on the
// divider when it was grabbed, so the divider stays under the pointer rather
// than jumping to it.
type dragState struct {
	kind dragKind
	off  int
}

// dividerAt reports which divider is at a screen position. The dividers are
// the two border lines that touch: the column Local ends on and Remote
// begins on, the column Processes ends on and Log begins on, the row above
// and below the file panes, and (narrow only) the row above and below Log.
func (a App) dividerAt(x, y int) dragKind {
	if a.tooSmall() || y < 1 || y > a.height-2 {
		return dragNone
	}
	_, panelH, bottomH := a.heights()
	first := 1 + panelH // first row of the bottom area
	if y == first-1 || y == first {
		return dragRows
	}
	if a.narrow() {
		procH, _ := a.stackedHeights(bottomH)
		if y == first+procH-1 || y == first+procH {
			return dragStacked
		}
		return dragNone
	}
	if y < first {
		if w := a.panelWidth(); x == w-1 || x == w {
			return dragColumns
		}
		return dragNone
	}
	if w, _ := a.bottomWidths(); x == w-1 || x == w {
		return dragBottomCols
	}
	return dragNone
}

// startDrag arms a drag on the divider at (x, y), recording where the
// pointer grabbed it.
func (a App) startDrag(k dragKind, x, y int) App {
	switch k {
	case dragColumns:
		a.drag = dragState{kind: k, off: x - a.panelWidth()}
	case dragBottomCols:
		w, _ := a.bottomWidths()
		a.drag = dragState{kind: k, off: x - w}
	case dragRows:
		_, panelH, _ := a.heights()
		a.drag = dragState{kind: k, off: y - (1 + panelH)}
	case dragStacked:
		_, panelH, bottomH := a.heights()
		procH, _ := a.stackedHeights(bottomH)
		a.drag = dragState{kind: k, off: y - (1 + panelH + procH)}
	}
	return a
}

// handleMotion moves the divider being dragged to the pointer. Motion with
// no drag, or after a dialog or menu took over, ends the drag.
func (a App) handleMotion(m tea.Mouse) (tea.Model, tea.Cmd) {
	if a.drag.kind == dragNone {
		return a, nil
	}
	if m.Button != tea.MouseLeft || a.tooSmall() || a.dialogOpen() || a.focus == focusConnectionBar || a.menu.open {
		a.drag = dragState{}
		return a, nil
	}
	return a.dragTo(a.drag, m.X, m.Y), nil
}

// dragTo puts the dragged divider where the pointer is, clamped so no pane
// gets smaller than its floor, and re-sizes every pane to match.
func (a App) dragTo(d dragState, x, y int) App {
	switch d.kind {
	case dragColumns:
		left := clampInt(x-d.off, minFilePaneWidth, a.width-minFilePaneWidth)
		a.split.col = float64(left) / float64(a.width)
	case dragBottomCols:
		left := clampInt(x-d.off, minFilePaneWidth, a.width-minFilePaneWidth)
		a.split.bottomCol = float64(left) / float64(a.width)
	case dragRows:
		avail := a.height - 2
		panelH := clampInt(y-d.off-1, panelMinHeight, avail-bottomMinHeight)
		a.split.row = float64(panelH) / float64(avail)
	case dragStacked:
		_, panelH, bottomH := a.heights()
		first := 1 + panelH
		procH := clampInt(y-d.off-first, minStackedPaneHeight, bottomH-minStackedPaneHeight)
		a.split.proc = float64(procH) / float64(bottomH)
	}
	return a.resizePanels()
}
