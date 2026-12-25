package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func item(t *testing.T, a App, title, label string) menuItem {
	t.Helper()
	for _, m := range a.menus() {
		for _, it := range m.items {
			if m.title == title && it.label == label {
				return it
			}
		}
	}
	t.Fatalf("no item %s/%s", title, label)
	return menuItem{}
}

func TestMenuTitles(t *testing.T) {
	var titles []string
	for _, m := range mouseApp(120, 3).menus() {
		titles = append(titles, m.title)
	}
	if got := strings.Join(titles, " "); got != "File Selection Transfer View Help" {
		t.Fatal(got)
	}
}

func TestMenuEnabled(t *testing.T) {
	base := mouseApp(120, 3)
	bottom, remote, root := base, base, base
	bottom.focus = focusLog
	remote.focus = focusRemote
	root.local, _ = root.local.WithFiles(testFiles("l", 1), "/")
	for _, tc := range []struct {
		a           App
		menu, label string
		enabled     bool
	}{
		{base, "File", "Disconnect", false},
		{base, "Transfer", "Upload marked", true},
		{bottom, "Selection", "Delete…", false},
		{base, "Selection", "Permissions…", false},
		{root, "Selection", "Go to parent", false},
		{remote, "Selection", "Permissions…", true},
	} {
		if got := item(t, tc.a, tc.menu, tc.label).enabled; got != tc.enabled {
			t.Errorf("%s/%s focus %v: enabled %v", tc.menu, tc.label, tc.a.focus, got)
		}
	}
}

func TestMenuRunMatchesKey(t *testing.T) {
	a := mouseApp(120, 3)
	byMenu, _ := item(t, a, "Selection", "Delete…").run(a)
	byKey, _ := send(mouseApp(120, 3), tea.KeyPressMsg{Code: 'd', Text: "d"})
	if !byMenu.local.deleting || !byKey.local.deleting {
		t.Fatalf("menu %v key %v", byMenu.local.deleting, byKey.local.deleting)
	}
}

func TestMenuShowsRemappedKey(t *testing.T) {
	old := keyDelete.Keys()
	defer keyDelete.SetKeys(old...)
	ApplyKeyOverrides(map[string]string{"delete": "x"})
	if got := item(t, mouseApp(120, 3), "Selection", "Delete…").keys.Keys()[0]; got != "x" {
		t.Fatal(got)
	}
}

func TestNarrowPanelSwitch(t *testing.T) {
	a := mouseApp(60, 3)
	a, _ = item(t, a, "View", "Show Remote panel").run(a)
	if a.focus != focusRemote {
		t.Fatalf("focus %v", a.focus)
	}
	for _, m := range mouseApp(120, 3).menus() {
		for _, it := range m.items {
			if strings.HasPrefix(it.label, "Show Remote") {
				t.Fatal("switch item in the wide layout")
			}
		}
	}
}

var (
	f10     = tea.KeyPressMsg{Code: tea.KeyF10}
	arrowDn = tea.KeyPressMsg{Code: tea.KeyDown}
	arrowRt = tea.KeyPressMsg{Code: tea.KeyRight}
)

func typed(a App, k tea.KeyPressMsg) App {
	a, _ = send(a, k)
	return a
}

func TestF10OpensFirstMenu(t *testing.T) {
	a := typed(mouseApp(120, 3), f10)
	if !a.menu.open || a.menu.index != 0 {
		t.Fatalf("%+v", a.menu)
	}
	locate(t, a, "Connect…")
}

func TestArrowsSkipDisabled(t *testing.T) {
	a := typed(mouseApp(120, 3), f10)
	a = typed(a, arrowDn) // over the disabled Disconnect, Favorites and Recent
	if got := a.menus()[0].items[a.menu.item].label; got != "Quit" {
		t.Fatal(got)
	}
	if a = typed(a, arrowRt); a.menu.index != 1 {
		t.Fatalf("index %d", a.menu.index)
	}
}

func TestEnterRunsAndCloses(t *testing.T) {
	a := typed(typed(mouseApp(120, 3), f10), enter)
	if a.menu.open || a.focus != focusConnectionBar {
		t.Fatalf("open %v focus %v", a.menu.open, a.focus)
	}
}

func TestEscCloses(t *testing.T) {
	a := typed(typed(mouseApp(120, 3), f10), tea.KeyPressMsg{Code: tea.KeyEsc})
	if a.menu.open {
		t.Fatal("still open")
	}
}

func TestOpenMenuSwallowsKeys(t *testing.T) {
	a := typed(typed(mouseApp(120, 3), f10), tea.KeyPressMsg{Code: 'd', Text: "d"})
	if a.local.deleting {
		t.Fatal("d reached the panel")
	}
	a.quit = nil
	if _, cmd := send(a, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}); cmd == nil {
		t.Fatal("ctrl+c did nothing")
	}
}

func TestClickTitleOpensThenItemRuns(t *testing.T) {
	a, _ := click(t, mouseApp(120, 3), "Selection")
	a, _ = click(t, a, "Delete…")
	if !a.local.deleting || a.menu.open {
		t.Fatalf("deleting %v open %v", a.local.deleting, a.menu.open)
	}
}

func TestClickOtherTitleSwitchesMenu(t *testing.T) {
	a, _ := click(t, mouseApp(120, 3), "File")
	a, _ = click(t, a, "View")
	locate(t, a, "Show hidden files")
}

func TestClickOutsideCloses(t *testing.T) {
	a := mouseApp(120, 3)
	x, y := locate(t, a, "rfile01")
	a, _ = click(t, a, "File")
	a, _ = send(a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if a.menu.open || a.focus != focusLocal || a.remote.list.Index() != 0 {
		t.Fatalf("open %v focus %v row %d", a.menu.open, a.focus, a.remote.list.Index())
	}
}

func TestClickDisabledItemKeepsMenuOpen(t *testing.T) {
	a, _ := click(t, mouseApp(120, 3), "File")
	a, _ = click(t, a, "Disconnect")
	if !a.menu.open {
		t.Fatal("closed")
	}
}

func TestWheelIgnoredWhileMenuOpen(t *testing.T) {
	a := mouseApp(120, 10)
	x, y := locate(t, a, "rfile01")
	a = wheel(typed(a, f10), x, y, tea.MouseWheelDown)
	if a.remote.list.Index() != 0 {
		t.Fatal("wheel scrolled under the menu")
	}
}

func TestDialogClosesMenu(t *testing.T) {
	reply := make(chan bool, 1)
	a := typed(mouseApp(120, 3), f10)
	a, _ = send(a, hostKeyPromptMsg{reply: reply})
	if a.menu.open {
		t.Fatal("menu stayed open over the host key question")
	}
	typed(a, tea.KeyPressMsg{Code: 'n', Text: "n"})
	if <-reply {
		t.Fatal("trusted")
	}
}

func TestDisconnectedWhileMenuOpen(t *testing.T) {
	a := mouseApp(120, 3)
	a.connected = true
	a, _ = click(t, a, "File")
	a.connected = false
	before := len(a.log.entries)
	a, cmd := click(t, a, "Disconnect")
	if cmd != nil || len(a.log.entries) != before {
		t.Fatal("disconnect ran")
	}
}

func TestDropdownsFitMinimumSize(t *testing.T) {
	for i := range menuTitles {
		a := mouseApp(60, 3)
		a, _ = send(a, tea.WindowSizeMsg{Width: 60, Height: 23})
		a = a.openMenu(i)
		items := a.menus()[i].items
		locate(t, a, items[len(items)-1].label)
	}
}
