package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/skullvalanche/stfu_ftp/internal/model"
)

var dKey = tea.KeyPressMsg{Code: 'd', Text: "d"}

func screen(a App) string { return strings.Join(screenLines(a), "\n") }

func TestPromptIsAnOverlay(t *testing.T) {
	a := typed(mouseApp(120, 3), dKey)
	for _, want := range []string{"Delete — Local", "from Local?", filepath.Clean("/home/me")} {
		if !strings.Contains(screen(a), want) {
			t.Errorf("screen lacks %q", want)
		}
	}
}

func TestDeletePromptListsNames(t *testing.T) {
	a := mouseApp(120, 7)
	for i := range 7 {
		a.local.marked[fmt.Sprintf("lfile%02d", i)] = true
	}
	a = typed(a, dKey)
	for _, want := range []string{"Delete 7 items from Local?", "…and 2 more"} {
		if !strings.Contains(screen(a), want) {
			t.Errorf("screen lacks %q", want)
		}
	}
}

func TestDeletePromptHostileName(t *testing.T) {
	p := mouseApp(120, 3).local
	p, _ = p.WithFiles([]model.FileInfo{{Name: "\x1b]0;x\a" + strings.Repeat("n", 200)}}, "/home/me")
	p, _ = p.startDelete()
	view, ok := p.promptView(60)
	if !ok || strings.Contains(view, "\x1b]0;") {
		t.Fatalf("ok %v: %q", ok, view)
	}
	if w := lipgloss.Width(view); w > 60 {
		t.Fatalf("width %d", w)
	}
}

func TestPromptTakesAllInput(t *testing.T) {
	a := mouseApp(120, 3)
	x, y := locate(t, a, "rfile01")
	a = typed(a, dKey)
	a = typed(a, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	a, _ = send(a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a = typed(a, f10)
	if a.focus != focusLocal || a.menu.open || !a.local.deleting {
		t.Fatalf("focus %v menu %v deleting %v", a.focus, a.menu.open, a.local.deleting)
	}
	_, cmd := send(a, enter)
	if cmd == nil {
		t.Fatal("enter did nothing")
	}
	if _, ok := cmd().(deleteMsg); !ok {
		t.Fatalf("%#v", cmd())
	}
}
