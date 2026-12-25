package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A left click in the top-left of a wide terminal: the Local panel.
func TestMouseClickFocusesLocalPanel(t *testing.T) {
	a := NewApp(nil, false, nil, "dev", false)
	a.focus = focusProcesses
	a.width = 120
	a.height = 40

	model, _ := a.Update(tea.MouseClickMsg{X: 10, Y: 5, Button: tea.MouseLeft})

	if got := model.(App).focus; got != focusLocal {
		t.Fatalf("want focusLocal after clicking the left half, got %v", got)
	}
}

// A left click in the top-right: the Remote panel.
func TestMouseClickFocusesRemotePanel(t *testing.T) {
	a := NewApp(nil, false, nil, "dev", false)
	a.focus = focusProcesses
	a.width = 120
	a.height = 40

	model, _ := a.Update(tea.MouseClickMsg{X: 100, Y: 5, Button: tea.MouseLeft})

	if got := model.(App).focus; got != focusRemote {
		t.Fatalf("want focusRemote after clicking the right half, got %v", got)
	}
}

// A left click in the bottom-left: Processes; bottom-right: Log.
func TestMouseClickFocusesBottomPanels(t *testing.T) {
	for _, tc := range []struct {
		x, y int
		want focus
	}{{10, 30, focusProcesses}, {100, 30, focusLog}} {
		a := NewApp(nil, false, nil, "dev", false)
		a.focus = focusProcesses
		a.width = 120
		a.height = 40

		model, _ := a.Update(tea.MouseClickMsg{X: tc.x, Y: tc.y, Button: tea.MouseLeft})

		if got := model.(App).focus; got != tc.want {
			t.Errorf("click (%d,%d): want focus %v, got %v", tc.x, tc.y, tc.want, got)
		}
	}
}

// Only a left click moves the focus; right click is ignored.
func TestRightClickDoesNotChangeFocus(t *testing.T) {
	a := NewApp(nil, false, nil, "dev", false)
	a.focus = focusLocal
	a.width = 120
	a.height = 40

	model, _ := a.Update(tea.MouseClickMsg{X: 100, Y: 5, Button: tea.MouseRight})

	if got := model.(App).focus; got != focusLocal {
		t.Fatalf("right click moved the focus to %v, want it left alone", got)
	}
}

// Clicks while a quit dialog owns the keyboard are ignored.
func TestClickWhileQuitDialogIgnored(t *testing.T) {
	a := NewApp(nil, false, nil, "dev", false)
	a.focus = focusConnectionBar
	a.width = 60
	a.height = 10
	a.quit = &quitDialog{}

	model, _ := a.Update(tea.MouseClickMsg{X: 100, Y: 5, Button: tea.MouseLeft})

	if got := model.(App).focus; got != focusConnectionBar {
		t.Fatalf("a click under the quit dialog moved the focus to %v, want it ignored", got)
	}
}

// A click inside the connection dialog picks the field under the pointer.
func TestClickInsideConnectionDialogFocusesField(t *testing.T) {
	a := NewApp(nil, false, nil, "dev", false)
	a.focus = focusConnectionBar
	a.width = 60
	a.height = 10

	model, _ := a.Update(tea.MouseClickMsg{X: 20, Y: 3, Button: tea.MouseLeft})

	if got := model.(App).connBar.focused; got != fieldHost {
		t.Fatalf("clicking the Host row focused field %v, want fieldHost", got)
	}
}
