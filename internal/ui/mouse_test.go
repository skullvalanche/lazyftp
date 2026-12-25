package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/skullvalanche/stfu_ftp/internal/model"
)

func send(a App, msg tea.Msg) (App, tea.Cmd) {
	m, cmd := a.Update(msg)
	return m.(App), cmd
}

func testFiles(prefix string, n int) []model.FileInfo {
	files := []model.FileInfo{{Name: prefix + "dir", Type: model.FileTypeDir}}
	for i := range n {
		files = append(files, model.FileInfo{Name: fmt.Sprintf("%sfile%02d", prefix, i)})
	}
	return files
}

func mouseApp(width, n int) App {
	a := NewApp(nil, false, nil, "dev", false)
	a.focus = focusLocal
	a, _ = send(a, tea.WindowSizeMsg{Width: width, Height: 30})
	a.local, _ = a.local.WithFiles(testFiles("l", n), "/home/me")
	a.remote, _ = a.remote.WithFiles(testFiles("r", n), "/srv/data")
	return a
}

// locate finds text on the rendered screen, so hit-testing is checked against
// what is drawn rather than against the same arithmetic.
func locate(t *testing.T, a App, text string) (x, y int) {
	t.Helper()
	for y, line := range strings.Split(ansi.Strip(a.render()), "\n") {
		if i := strings.Index(line, text); i >= 0 {
			return ansi.StringWidth(line[:i]), y
		}
	}
	t.Fatalf("%q is not on screen:\n%s", text, ansi.Strip(a.render()))
	return 0, 0
}

func click(t *testing.T, a App, text string) (App, tea.Cmd) {
	t.Helper()
	x, y := locate(t, a, text)
	return send(a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
}

func wheel(a App, x, y int, b tea.MouseButton) App {
	a, _ = send(a, tea.MouseWheelMsg{X: x, Y: y, Button: b})
	return a
}

func cursorName(p Panel) string {
	item, _ := p.list.SelectedItem().(fileItem)
	return item.file.Name
}

func TestClickSelectsRow(t *testing.T) {
	a := mouseApp(120, 5)
	a, cmd := click(t, a, "rfile02")
	if a.focus != focusRemote || cursorName(a.remote) != "rfile02" {
		t.Fatalf("focus %v cursor %q", a.focus, cursorName(a.remote))
	}
	if cmd != nil {
		t.Fatal("a single click must not activate the row")
	}
}

func TestClickSelectsRowOnLaterPage(t *testing.T) {
	a := mouseApp(120, 60)
	a.local.list.Paginator.Page = 1
	a.local.list.Select(a.local.list.Paginator.PerPage)
	want := fmt.Sprintf("lfile%02d", a.local.list.Paginator.PerPage+1)
	a, _ = click(t, a, want)
	if got := cursorName(a.local); got != want {
		t.Fatalf("cursor %q, want %q", got, want)
	}
}

func TestDoubleClickOpensDirectory(t *testing.T) {
	a := mouseApp(120, 3)
	a, _ = click(t, a, "ldir/")
	_, cmd := click(t, a, "ldir/")
	if cmd == nil {
		t.Fatal("no command")
	}
	if got := cmd(); got != (NavigateMsg{Panel: a.local.title, Path: filepath.Join("/home/me", "ldir")}) {
		t.Fatalf("got %#v", got)
	}
}

func TestDoubleClickFileShowsInfo(t *testing.T) {
	a := mouseApp(120, 3)
	a, _ = click(t, a, "lfile01")
	_, cmd := click(t, a, "lfile01")
	if cmd == nil {
		t.Fatal("no command")
	}
	if msg, ok := cmd().(showFileInfoMsg); !ok || msg.File.Name != "lfile01" {
		t.Fatalf("got %#v", msg)
	}
}

func TestSlowSecondClickIsNotADoubleClick(t *testing.T) {
	a := mouseApp(120, 3)
	a, _ = click(t, a, "ldir/")
	a.lastClick.at = a.lastClick.at.Add(-time.Second)
	if _, cmd := click(t, a, "ldir/"); cmd != nil {
		t.Fatal("two slow clicks opened the directory")
	}
}

func TestDoubleClickDotDotGoesToParent(t *testing.T) {
	a := mouseApp(120, 3)
	a, _ = click(t, a, "..")
	a, cmd := click(t, a, "..")
	if cmd == nil {
		t.Fatal("no command")
	}
	if got := cmd(); got != (NavigateMsg{Panel: a.local.title, Path: filepath.Dir("/home/me")}) {
		t.Fatalf("got %#v", got)
	}
	if n := len(a.local.list.Items()); n != 4 {
		t.Fatalf(".. must not be a list item: %d items", n)
	}
}

func TestNoDotDotAtRoot(t *testing.T) {
	a := mouseApp(120, 3)
	a.local, _ = a.local.WithFiles(testFiles("l", 3), "/")
	a.remote, _ = a.remote.WithFiles(testFiles("r", 3), "/")
	if strings.Contains(ansi.Strip(a.render()), " .. ") {
		t.Fatal(".. shown at the root")
	}
}

func TestDotDotSitsDirectlyAboveTheFirstFile(t *testing.T) {
	a := mouseApp(120, 3)
	_, parent := locate(t, a, "..  ")
	_, first := locate(t, a, "ldir/")
	if first != parent+1 {
		t.Fatalf(".. on line %d, first file on line %d", parent, first)
	}
}

func TestWheelMovesCursorOfHoveredPanel(t *testing.T) {
	a := mouseApp(120, 10)
	x, y := locate(t, a, "rfile01")
	a = wheel(a, x, y, tea.MouseWheelDown)
	if a.focus != focusLocal {
		t.Fatalf("wheel moved focus to %v", a.focus)
	}
	if a.remote.list.Index() != 3 || a.local.list.Index() != 0 {
		t.Fatalf("remote %d local %d", a.remote.list.Index(), a.local.list.Index())
	}
	a = wheel(a, x, y, tea.MouseWheelUp)
	a = wheel(a, x, y, tea.MouseWheelUp)
	if a.remote.list.Index() != 0 {
		t.Fatalf("index %d, want clamped to 0", a.remote.list.Index())
	}
}

func TestWheelScrollsHoveredBottomPanelOnly(t *testing.T) {
	a := mouseApp(120, 3)
	for i := range 40 {
		a.log = a.log.Add(fmt.Sprintf("entry%02d", i), LogSuccess)
	}
	a.focus = focusProcesses
	x, y := locate(t, a, "entry39")
	before := a.log.viewport.YOffset()
	a = wheel(a, x, y, tea.MouseWheelUp)
	if a.log.viewport.YOffset() >= before {
		t.Fatal("log did not scroll")
	}

	a.focus = focusLog
	offset := a.log.viewport.YOffset()
	a = wheel(a, 2, y, tea.MouseWheelUp) // over Processes
	if a.log.viewport.YOffset() != offset {
		t.Fatal("wheel over Processes scrolled the focused Log")
	}
}

func TestMouseIgnoredWhilePanelPromptOpen(t *testing.T) {
	a := mouseApp(120, 10)
	a, _ = click(t, a, "lfile01")
	x, y := locate(t, a, "lfile04")
	a.local.deleting = true
	a, _ = send(a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a = wheel(a, x, y, tea.MouseWheelDown)
	if got := cursorName(a.local); got != "lfile01" {
		t.Fatalf("cursor moved to %q under a delete prompt", got)
	}
}

func TestWheelIgnoredUnderDialog(t *testing.T) {
	a := mouseApp(120, 10)
	x, y := locate(t, a, "lfile01")
	a.helpOpen = true
	a = wheel(a, x, y, tea.MouseWheelDown)
	if a.local.list.Index() != 0 {
		t.Fatal("wheel reached the list under a dialog")
	}
}

func TestNarrowClickKeepsRemoteVisible(t *testing.T) {
	a := mouseApp(60, 5)
	a.focus = focusRemote
	a, _ = click(t, a, "rfile02")
	if a.focus != focusRemote || cursorName(a.remote) != "rfile02" {
		t.Fatalf("focus %v cursor %q", a.focus, cursorName(a.remote))
	}
}

// Clicking the sort label at the right of a pane's path line cycles that
// pane's sort column, as "s" does, without touching the other pane.
func TestClickSortIndicatorCyclesTheSort(t *testing.T) {
	a := mouseApp(120, 3) // 120 wide: Local and Remote 60 columns each
	base := a
	x, y := locate(t, a, "Name ▲")
	if y != 2 {
		t.Fatalf("sort label on row %d, want the path line row 2", y)
	}
	a, _ = send(a, tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if a.local.sortBy != sortBySize || a.local.sortDesc {
		t.Fatalf("Local sort after click: %v desc=%v, want Size ascending", a.local.sortBy, a.local.sortDesc)
	}
	if a.remote.sortBy != base.remote.sortBy {
		t.Errorf("Remote sort changed to %v", a.remote.sortBy)
	}

	// The Remote label sits at the right end of its own pane (60 columns,
	// starting at column 60): "Name ▲" is the last 6 cells of its content.
	a2 := base
	a2.focus = focusLocal
	a2, _ = send(a2, tea.MouseClickMsg{X: 120 - 2 - 3, Y: 2, Button: tea.MouseLeft})
	if a2.remote.sortBy != sortBySize {
		t.Errorf("click on the Remote label did not sort Remote: %v", a2.remote.sortBy)
	}
	if a2.local.sortBy != base.local.sortBy {
		t.Errorf("click in Remote changed Local sort to %v", a2.local.sortBy)
	}

	// Clicking the path text, left of the label, changes nothing.
	a = base
	a, _ = send(a, tea.MouseClickMsg{X: 5, Y: 2, Button: tea.MouseLeft})
	if a.local.sortBy != base.local.sortBy {
		t.Errorf("click on the path changed the sort to %v", a.local.sortBy)
	}
}

// With a filter applied the match counter takes the label's place; clicking
// there must not sort.
func TestClickCounterWhereSortLabelWasDoesNothing(t *testing.T) {
	a := mouseApp(120, 3)
	a.local.list.SetFilterText("file")
	x, y := locate(t, a, "Name ▲")
	a, _ = send(a, tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if a.local.sortBy != sortByName {
		t.Errorf("click on the counter changed the sort to %v", a.local.sortBy)
	}
}

// Clicking the direction arrow in the sort label flips the order, as "S"
// does, leaving the column alone; the column name still cycles the column.
func TestClickSortArrowFlipsDirection(t *testing.T) {
	base := mouseApp(120, 3) // Local is 60 columns; "Name ▲" ends at column 57
	arrow := tea.MouseClickMsg{X: 57, Y: 2, Button: tea.MouseLeft}

	a, _ := send(base, arrow)
	if a.local.sortBy != sortByName || !a.local.sortDesc {
		t.Fatalf("after arrow click: %v desc=%v, want Name descending", a.local.sortBy, a.local.sortDesc)
	}
	if x, y := locate(t, a, "Name ▼"); x != 52 || y != 2 {
		t.Errorf("label drawn at %d,%d, want 52,2", x, y)
	}
	if a.remote.sortDesc || a.remote.sortBy != sortByName {
		t.Errorf("Remote changed: %v desc=%v", a.remote.sortBy, a.remote.sortDesc)
	}
	a, _ = send(a, arrow)
	if a.local.sortDesc {
		t.Error("second arrow click did not return to ascending")
	}

	// From descending, clicking the column name cycles the column and goes
	// back to ascending, as "s" does.
	a, _ = send(base, arrow)
	a, _ = send(a, tea.MouseClickMsg{X: 54, Y: 2, Button: tea.MouseLeft})
	if a.local.sortBy != sortBySize || a.local.sortDesc {
		t.Errorf("after name click: %v desc=%v, want Size ascending", a.local.sortBy, a.local.sortDesc)
	}
}
