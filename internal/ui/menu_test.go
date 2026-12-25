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
