package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func pressAt(a App, x, y int) App {
	a, _ = send(a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return a
}

func moveTo(a App, x, y int) App {
	a, _ = send(a, tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft})
	return a
}

func releaseAt(a App, x, y int) App {
	a, _ = send(a, tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	return a
}

func TestDragColumnDivider(t *testing.T) {
	a := mouseApp(100, 3) // 100x30, wide layout
	if a.panelWidth() != 50 {
		t.Fatalf("start width %d", a.panelWidth())
	}
	// The divider is drawn between the two panels; grab it where Remote's
	// edge begins.
	x, _ := locate(t, a, "╭─ Remote")
	a = pressAt(a, x, 5)
	a = moveTo(a, 30, 5)
	if a.panelWidth() != 30 {
		t.Fatalf("after drag width %d, want 30", a.panelWidth())
	}
	// Render must follow: Remote's title moves with its panel.
	if got, _ := locate(t, a, "╭─ Remote"); got != 30 {
		t.Errorf("Remote panel drawn at column %d, want 30", got)
	}
	// Both halves still add up to the terminal width: Remote takes what
	// Local leaves, while the bottom pair keeps its own divider.
	if got, _ := locate(t, a, "╭─ Log"); got != 50 {
		t.Errorf("Log panel drawn at column %d, want 50", got)
	}
	for _, line := range strings.Split(ansi.Strip(a.render()), "\n") {
		if w := ansi.StringWidth(line); w != 100 {
			t.Errorf("line width %d, want 100: %q", w, line)
		}
	}
	// Releasing ends the drag; later motion leaves the divider alone.
	a = releaseAt(a, 30, 5)
	a = moveTo(a, 10, 5)
	if a.panelWidth() != 30 {
		t.Errorf("motion after release moved the divider to %d", a.panelWidth())
	}
}

func TestDragColumnDividerClampsToMinimums(t *testing.T) {
	a := mouseApp(100, 3)
	x, _ := locate(t, a, "╭─ Remote")
	a = pressAt(a, x, 5)
	a = moveTo(a, 0, 5)
	if a.panelWidth() != minFilePaneWidth {
		t.Errorf("dragged to the left edge: width %d, want %d", a.panelWidth(), minFilePaneWidth)
	}
	a = moveTo(a, 99, 5)
	if a.panelWidth() != 100-minFilePaneWidth {
		t.Errorf("dragged to the right edge: width %d, want %d", a.panelWidth(), 100-minFilePaneWidth)
	}
}

func TestDragRowDivider(t *testing.T) {
	a := mouseApp(100, 3) // 100x30: avail 28, files 20, bottom 8
	_, panelH, bottomH := a.heights()
	if panelH != 20 || bottomH != 8 {
		t.Fatalf("start heights %d/%d", panelH, bottomH)
	}
	first := 1 + panelH // first row of the bottom area
	a = pressAt(a, 50, first)
	a = moveTo(a, 50, 15) // divider moves up to row 15: files 14 rows
	_, panelH, bottomH = a.heights()
	if panelH != 14 || bottomH != 14 {
		t.Fatalf("after drag heights %d/%d, want 14/14", panelH, bottomH)
	}
	if _, y := locate(t, a, "╭─ Processes"); y != 15 {
		t.Errorf("bottom panes drawn at row %d, want 15", y)
	}
	// Dragging back down keeps the divider under the pointer (no jump).
	a = moveTo(a, 50, 20)
	if _, panelH, _ = a.heights(); panelH != 19 {
		t.Errorf("divider at row 20 gave %d file rows, want 19", panelH)
	}
}

func TestDragRowDividerClampsToMinimums(t *testing.T) {
	a := mouseApp(100, 3)
	_, panelH, _ := a.heights()
	a = pressAt(a, 50, 1+panelH)
	a = moveTo(a, 50, 1) // topmost row a drag can reach
	if _, panelH, bottomH := a.heights(); panelH != panelMinHeight || bottomH != 28-panelMinHeight {
		t.Errorf("dragged to the top: heights %d/%d", panelH, bottomH)
	}
	a = moveTo(a, 50, 29)
	if _, panelH, bottomH := a.heights(); bottomH != bottomMinHeight {
		t.Errorf("dragged to the bottom: heights %d/%d, want bottom %d", panelH, bottomH, bottomMinHeight)
	}
}

func TestDraggedSplitFollowsTerminalResize(t *testing.T) {
	a := mouseApp(100, 3)
	x, _ := locate(t, a, "╭─ Remote")
	a = pressAt(a, x, 5)
	a = moveTo(a, 30, 5) // 30% of 100 columns
	a, _ = send(a, tea.WindowSizeMsg{Width: 200, Height: 30})
	if a.panelWidth() != 60 {
		t.Errorf("resized to 200 wide: panel width %d, want 60", a.panelWidth())
	}
}

func TestDragStackedDividerInNarrowLayout(t *testing.T) {
	a := mouseApp(60, 3)
	a, _ = send(a, tea.WindowSizeMsg{Width: 60, Height: 31}) // avail 29: files 20, bottom 9
	_, panelH, bottomH := a.heights()
	procH, logH := a.stackedHeights(bottomH)
	if panelH != 20 || procH != 4 || logH != 5 {
		t.Fatalf("start heights panel %d, processes %d, log %d", panelH, procH, logH)
	}
	first := 1 + panelH
	a = pressAt(a, 10, first+procH)
	a = moveTo(a, 10, first+5) // Processes grows by one row
	procH, logH = a.stackedHeights(bottomH)
	if procH != 5 || logH != 4 {
		t.Fatalf("after drag: processes %d, log %d, want 5/4", procH, logH)
	}
	if _, y := locate(t, a, "╭─ Log"); y != first+5 {
		t.Errorf("Log drawn at row %d, want %d", y, first+5)
	}
	// Cannot shrink either below the floor.
	a = moveTo(a, 10, first+1)
	if procH, logH = a.stackedHeights(bottomH); procH != minStackedPaneHeight || logH != bottomH-procH {
		t.Errorf("clamped to the top: processes %d, log %d", procH, logH)
	}
	a = moveTo(a, 10, first+bottomH-1)
	if procH, logH = a.stackedHeights(bottomH); logH != minStackedPaneHeight {
		t.Errorf("clamped to the bottom: processes %d, log %d", procH, logH)
	}
}

func TestDragBottomColumnDividerIsIndependent(t *testing.T) {
	a := mouseApp(100, 3) // 100x30: bottom area starts on row 21
	a = pressAt(a, 50, 22)
	a = moveTo(a, 70, 22)
	procW, logW := a.bottomWidths()
	if procW != 70 || logW != 30 {
		t.Fatalf("bottom widths %d/%d, want 70/30", procW, logW)
	}
	// The top pair did not move with it.
	if a.panelWidth() != 50 {
		t.Errorf("top divider moved to %d", a.panelWidth())
	}
	if got, _ := locate(t, a, "╭─ Log"); got != 70 {
		t.Errorf("Log drawn at column %d, want 70", got)
	}
	for _, line := range strings.Split(ansi.Strip(a.render()), "\n") {
		if w := ansi.StringWidth(line); w != 100 {
			t.Errorf("line width %d, want 100: %q", w, line)
		}
	}
	// And dragging the top divider leaves the bottom pair alone.
	a = releaseAt(a, 70, 22)
	a = pressAt(a, 50, 5)
	a = moveTo(a, 30, 5)
	a = releaseAt(a, 30, 5)
	if a.panelWidth() != 30 {
		t.Errorf("top divider at %d, want 30", a.panelWidth())
	}
	if procW, _ = a.bottomWidths(); procW != 70 {
		t.Errorf("bottom divider moved to %d, want 70", procW)
	}
}

func TestClickPicksBottomPaneByItsOwnDivider(t *testing.T) {
	a := mouseApp(100, 3)
	a = pressAt(a, 50, 22)
	a = moveTo(a, 80, 22) // Processes 80 wide, Log 20
	a = releaseAt(a, 80, 22)
	if pane, _, ok := a.paneAt(75, 23); !ok || pane != focusProcesses {
		t.Errorf("x=75 in the bottom area: pane %v, want Processes", pane)
	}
	if pane, _, ok := a.paneAt(85, 23); !ok || pane != focusLog {
		t.Errorf("x=85 in the bottom area: pane %v, want Log", pane)
	}
	if pane, _, ok := a.paneAt(75, 5); !ok || pane != focusRemote {
		t.Errorf("x=75 in the file panes: pane %v, want Remote", pane)
	}
}

func TestClickingDividerDoesNothingElse(t *testing.T) {
	a := mouseApp(100, 3)
	a.focus = focusLocal
	x, _ := locate(t, a, "╭─ Remote")
	a = pressAt(a, x, 5)
	a = releaseAt(a, x, 5)
	if a.focus != focusLocal {
		t.Errorf("clicking the divider changed focus to %v", a.focus)
	}
	if a.panelWidth() != 50 {
		t.Errorf("clicking the divider moved it: width %d", a.panelWidth())
	}
}

func TestNoDraggingWhileDialogIsOpen(t *testing.T) {
	a := mouseApp(100, 3)
	a.helpOpen = true
	a = pressAt(a, 50, 5)
	a = moveTo(a, 20, 5)
	if a.drag.kind != dragNone || a.panelWidth() != 50 {
		t.Errorf("drag kind %v width %d: divider moved under a dialog", a.drag.kind, a.panelWidth())
	}
}
