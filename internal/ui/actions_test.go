package ui

import "testing"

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
