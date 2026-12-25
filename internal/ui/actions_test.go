package ui

import (
	"testing"

	"github.com/skullvalanche/stfu_ftp/internal/config"
)

func TestSetSort(t *testing.T) {
	p := mouseApp(120, 3).local
	p.sortDesc = true
	p, _ = p.setSort(sortBySize)
	if p.sortBy != sortBySize || p.sortDesc {
		t.Fatalf("sort %v desc %v", p.sortBy, p.sortDesc)
	}
}

func TestStartDeleteOnEmptyPanel(t *testing.T) {
	p, _ := NewPanel("Local", true).startDelete()
	if p.deleting {
		t.Fatal("prompted with nothing to delete")
	}
}

func TestStartFilterTakesInput(t *testing.T) {
	p, _ := mouseApp(120, 3).local.startFilter()
	if !p.Filtering() {
		t.Fatal("not filtering")
	}
}

func TestOpenFavoritesShowsList(t *testing.T) {
	a := mouseApp(120, 3)
	a.connBar = a.connBar.SetFavorites([]config.Connection{{Name: "nas", Host: "nas"}})
	a = a.openFavorites()
	if a.focus != focusConnectionBar || a.connBar.mode != modeList {
		t.Fatalf("focus %v mode %v", a.focus, a.connBar.mode)
	}
}

func TestOnPanelIgnoresBottomFocus(t *testing.T) {
	a := mouseApp(120, 3)
	a.focus = focusLog
	a, _ = a.onPanel(Panel.startMkdir)
	if a.local.creatingDir || a.remote.creatingDir {
		t.Fatal("acted on a panel without focus")
	}
}
