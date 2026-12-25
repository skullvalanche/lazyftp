package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/MawCeron/lazyftp/internal/client"
	"github.com/charmbracelet/x/ansi"
)

// fromConnMenu picks an item from the connection window's menu by mouse.
func fromConnMenu(t *testing.T, a App, label string) (App, tea.Cmd) {
	t.Helper()
	a, _ = click(t, a, "Connection")
	return click(t, a, label)
}

func TestConnectionMenuItems(t *testing.T) {
	for label, mode := range map[string]barMode{"Favorites…": modeList, "Recent…": modeHistory} {
		if a, _ := fromConnMenu(t, connApp(), label); a.connBar.mode != mode || a.menu.open {
			t.Errorf("%s: mode %v open %v", label, a.connBar.mode, a.menu.open)
		}
	}
	a := connApp()
	a.connBar = fillField(a.connBar, fieldHost, "nas.lan")
	if saved, _ := fromConnMenu(t, a, "Save…"); saved.connBar.mode != modeSave {
		t.Errorf("save: mode %v", saved.connBar.mode)
	}
	if _, cmd := fromConnMenu(t, a, "Connect "); cmd == nil {
		t.Error("connect: no command")
	} else if msg, ok := cmd().(ConnectMsg); !ok || msg.Host != "nas.lan" {
		t.Errorf("connect: %#v", cmd())
	}
	if closed, _ := fromConnMenu(t, a, "Close"); closed.focus != focusLocal {
		t.Errorf("close: focus %v", closed.focus)
	}
}

// The window has no action buttons, and its menu is the only one that opens.
func TestConnectionMenuReplacesButtons(t *testing.T) {
	a := connApp()
	for _, gone := range []string{"Connect (enter)", "Favorites (^o)", "Save (^s)"} {
		view := a.connBar.View(a.width)
		if strings.Contains(ansi.Strip(view), gone) {
			t.Errorf("window still shows %q", gone)
		}
	}
	if b, _ := click(t, a, "File"); b.menu.open {
		t.Error("File opened over the connection window")
	}
	a = typed(a, f10)
	if !a.menu.open || a.menus()[a.menu.index].title != "Connection" {
		t.Fatalf("F10: %+v", a.menu)
	}
	locate(t, a, "Favorites…")
	if a = typed(a, arrowRt); a.menu.index != 0 {
		t.Errorf("right left the only usable menu: %d", a.menu.index)
	}
	if a = typed(a, tea.KeyPressMsg{Code: tea.KeyEsc}); a.menu.open || a.focus != focusConnectionBar {
		t.Errorf("esc: open %v focus %v", a.menu.open, a.focus)
	}
}

func TestNoConnectionMenuOutsideTheForm(t *testing.T) {
	list := connApp()
	list.connBar = list.connBar.openFavorites()
	for name, a := range map[string]App{"panels": mouseApp(100, 3), "favorites": list} {
		if strings.Contains(screenLines(a)[0], "Connection") {
			t.Errorf("%s: %q", name, screenLines(a)[0])
		}
	}
}

func TestConnectionMenuFitsMinimumSize(t *testing.T) {
	a := connApp()
	a, _ = send(a, tea.WindowSizeMsg{Width: 60, Height: 20})
	a.connBar.protocol = client.FTP
	if w := lipgloss.Width(a.menuBarView()); w > 60 {
		t.Errorf("menu bar is %d wide", w)
	}
	locate(t, a, "Protocol:")
	a = typed(a, f10)
	locate(t, a, "Close")
}
