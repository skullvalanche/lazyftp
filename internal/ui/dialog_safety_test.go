package ui

import (
	"errors"
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/MawCeron/lazyftp/internal/model"
	"github.com/charmbracelet/x/ansi"
)

func TestLostSessionCancelsOpenPrompt(t *testing.T) {
	a := typed(mouseApp(120, 3), dKey)
	a, _ = send(a, sessionMsg{client: a.client, err: errors.New("gone")})
	if a.local.promptOpen() {
		t.Fatal("prompt still takes keys behind the connection dialog")
	}
	_, cmd := send(a, enter)
	if cmd != nil {
		if _, ok := cmd().(deleteMsg); ok {
			t.Fatal("enter deleted")
		}
	}
}

func rebind(t *testing.T, s string, bindings ...*key.Binding) {
	t.Helper()
	for _, b := range bindings {
		old := *b
		t.Cleanup(func() { *b = old })
		b.SetKeys(s)
	}
}

// These bindings only change what is shown: the handlers match others.
func TestButtonsSurviveRemappedDisplayKeys(t *testing.T) {
	rebind(t, "f12", &keyCancelHelp, &keyCancelFileInfo, &keyCancelConnection, &keyCancelConnecting,
		&keyBack, &keyCancelClose, &keyListChange, &keyListRemove, &keySaveConfirm, &keyReplaceOK)

	a := mouseApp(120, 3)
	a.helpOpen = true
	if a, _ = click(t, a, "[ Close (esc) ]"); a.helpOpen {
		t.Error("help still open")
	}
	a.fileInfoOpen = true
	if a, _ = click(t, a, "[ Close (esc) ]"); a.fileInfoOpen {
		t.Error("file info still open")
	}
	if a, _ = click(t, connApp(), "[ Close (esc) ]"); a.focus == focusConnectionBar {
		t.Error("connection dialog still open")
	}
	list := connApp()
	list.connBar.mode = modeList
	if a, _ = click(t, list, "[ Edit (e) ]"); a.connBar.mode != modeForm {
		t.Error("edit did nothing")
	}
	if _, cmd := click(t, list, "[ Delete (d) ]"); cmd == nil {
		t.Error("delete did nothing")
	}
	if a, _ = click(t, list, "[ Back (esc) ]"); a.connBar.mode != modeForm {
		t.Error("back did nothing")
	}
	save := connApp()
	save.connBar.mode = modeSave
	save.connBar.name.SetValue("new")
	save.connBar.name.Focus()
	if _, cmd := click(t, save, "[ Save (enter) ]"); cmd == nil {
		t.Error("save did nothing")
	}
	replace := connApp()
	replace.connBar.mode = modeReplace
	if _, cmd := click(t, replace, "[ Replace (y) ]"); cmd == nil {
		t.Error("replace did nothing")
	}
	connecting := mouseApp(120, 3)
	connecting.connecting = true
	if a, _ = click(t, connecting, "[ Cancel (esc) ]"); a.connecting {
		t.Error("still connecting")
	}
}

// A file name from a server must not pass for a button.
func TestNameSpellingAButtonIsNotClickable(t *testing.T) {
	a := mouseApp(120, 3)
	a.local, _ = a.local.WithFiles([]model.FileInfo{{Name: "[ Delete (enter) ]"}}, "/home/me")
	a = typed(a, dKey)
	if !a.local.deleting {
		t.Fatal("no prompt")
	}
	view, _, _ := a.activeDialog()
	x, y := a.overlayOrigin(view)
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		if i := strings.Index(line, "[ Delete (enter) ]"); i >= 0 {
			x += ansi.StringWidth(line[:i])
			break
		}
		y++
	}
	if _, cmd := send(a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}); cmd != nil {
		t.Fatal("clicking the name deleted it")
	}
	if _, _, ok := a.activeDialog(); !ok {
		t.Fatal("no dialog")
	}
}

func TestBlankKeyOverrideIsIgnored(t *testing.T) {
	old := keyQuitStay
	t.Cleanup(func() { keyQuitStay = old })
	ApplyKeyOverrides(map[string]string{"quit_stay": " "})
	if len(keyQuitStay.Keys()) == 0 {
		t.Fatal("binding left with no keys")
	}
}
