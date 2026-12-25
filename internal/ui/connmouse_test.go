package ui

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/MawCeron/lazyftp/internal/client"
	"github.com/MawCeron/lazyftp/internal/config"
)

// connApp is an app with the connection dialog open.
func connApp() App {
	a := mouseApp(100, 3)
	a.focus = focusConnectionBar
	a.connBar = a.connBar.SetFavorites([]config.Connection{fav})
	a.connBar = a.connBar.SetRecent([]config.Connection{fav})
	return a
}

func TestConnectionFormButtons(t *testing.T) {
	for label, mode := range map[string]barMode{"[ Favorites (^o) ]": modeList, "[ Recent (^r) ]": modeHistory} {
		if a, _ := click(t, connApp(), label); a.connBar.mode != mode {
			t.Errorf("%s: mode %v", label, a.connBar.mode)
		}
	}
	a := connApp()
	a.connBar = fillField(a.connBar, fieldHost, "nas.lan")
	saved, _ := click(t, a, "[ Save (^s) ]")
	if saved.connBar.mode != modeSave {
		t.Errorf("save: mode %v", saved.connBar.mode)
	}
	if _, cmd := click(t, a, "[ Connect (enter) ]"); cmd == nil {
		t.Error("connect: no command")
	} else if msg, ok := cmd().(ConnectMsg); !ok || msg.Host != "nas.lan" {
		t.Errorf("connect: %#v", cmd())
	}
	if closed, _ := click(t, a, "[ Close (esc) ]"); closed.focus != focusLocal {
		t.Errorf("close: focus %v", closed.focus)
	}
}

func TestProtocolArrows(t *testing.T) {
	a := connApp()
	a.connBar.focused = fieldHost
	before := a.connBar.protocol
	a, _ = click(t, a, "▸")
	if a.connBar.protocol != before.Next() || a.connBar.focused != fieldProtocol {
		t.Fatalf("protocol %v focused %v", a.connBar.protocol, a.connBar.focused)
	}
	if a, _ = click(t, a, "◂"); a.connBar.protocol != before {
		t.Fatalf("protocol %v", a.connBar.protocol)
	}
}

func TestConnectionDialogFitsMinimumSize(t *testing.T) {
	a := connApp()
	a, _ = send(a, tea.WindowSizeMsg{Width: 60, Height: 20})
	a.connBar.protocol = client.FTP // the tallest form: it carries a warning
	locate(t, a, "Protocol:")
	locate(t, a, "[ Close (esc) ]")
}

func TestFavoritesButtonsAndRows(t *testing.T) {
	a := connApp()
	a.connBar = a.connBar.openFavorites()
	if b, _ := click(t, a, "[ Back (esc) ]"); b.connBar.mode != modeForm {
		t.Errorf("back: mode %v", b.connBar.mode)
	}
	if b, _ := click(t, a, "[ Edit (e) ]"); b.connBar.mode != modeForm || b.connBar.inputs[fieldHost].Value() != fav.Host {
		t.Errorf("edit: mode %v", b.connBar.mode)
	}
	if _, cmd := click(t, a, "[ Delete (d) ]"); cmd == nil {
		t.Error("delete: no command")
	} else if _, ok := cmd().(deleteFavoriteMsg); !ok {
		t.Errorf("delete: %#v", cmd())
	}
	a, _ = click(t, a, "nas  sftp")
	_, cmd := click(t, a, "nas  sftp")
	if cmd == nil {
		t.Fatal("double-click did not connect")
	}
	if msg, ok := cmd().(ConnectMsg); !ok || msg.Host != fav.Host {
		t.Fatalf("%#v", cmd())
	}
}

func TestFavoritesRowsSurviveScroll(t *testing.T) {
	a := connApp()
	var many []config.Connection
	for i := range 20 {
		many = append(many, config.Connection{Name: fmt.Sprintf("srv%02d", i), Host: "h", Protocol: "SFTP"})
	}
	a.connBar = a.connBar.SetFavorites(many).openFavorites()
	a.connBar.cursor = 15
	a, _ = click(t, a, "srv13")
	if a.connBar.cursor != 13 {
		t.Fatalf("cursor %d", a.connBar.cursor)
	}
}

func TestSaveAndReplaceButtons(t *testing.T) {
	a := connApp()
	a.connBar = fillField(a.connBar, fieldHost, "nas.lan")
	a.connBar = fillField(a.connBar, fieldPass, "hunter2")
	a = typed(a, ctrlS)
	was := a.connBar.remember
	a, _ = click(t, a, "remember password")
	if a.connBar.remember == was {
		t.Error("box not toggled")
	}
	if b, _ := click(t, a, "[ Back (esc) ]"); b.connBar.mode != modeForm {
		t.Errorf("back: mode %v", b.connBar.mode)
	}
	a.connBar.name.SetValue(fav.Name)
	a, _ = click(t, a, "[ Save (enter) ]")
	if a.connBar.mode != modeReplace {
		t.Fatalf("mode %v", a.connBar.mode)
	}
	if _, cmd := click(t, a, "[ Replace (y) ]"); cmd == nil {
		t.Error("replace: no command")
	}
}

func TestCancelTransfersClicks(t *testing.T) {
	a, _, _ := withHeldUpload(t)
	a.width, a.height = 100, 30
	a = a.openCancelDialog()
	a, _ = click(t, a, "big.bin")
	if a.cancelling.selected == 0 {
		t.Error("row not selected")
	}
	b, _ := click(t, a, "[ Cancel selected (enter) ]")
	if b.cancelling.confirm.ID == 0 {
		t.Fatal("no question")
	}
	if c, _ := click(t, b, "[ Back (esc) ]"); c.cancelling.confirm.ID != 0 {
		t.Error("back did not go back")
	}
	if c, _ := click(t, a, "[ Close (esc) ]"); c.cancelling != nil {
		t.Error("still open")
	}
}

func TestStatusBarButtons(t *testing.T) {
	a := mouseApp(100, 3)
	a.connecting = true
	if b, _ := click(t, a, "[ Cancel (esc) ]"); b.connecting {
		t.Error("still connecting")
	}
	a = mouseApp(100, 3)
	a.local, _ = a.local.startFilter()
	a = typed(a, tea.KeyPressMsg{Code: 'l', Text: "l"})
	if b, _ := click(t, a, "[ Apply (enter) ]"); b.local.Filtering() {
		t.Error("still typing")
	}
	if b, _ := click(t, a, "[ Clear (esc) ]"); b.local.HasFilter() {
		t.Error("filter not cleared")
	}
	a = mouseApp(100, 3)
	a.local.list.SetFilterText("file")
	if b, _ := click(t, a, "[ Clear (esc) ]"); b.local.HasFilter() {
		t.Error("applied filter not cleared")
	}
}
