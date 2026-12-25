package ui

import (
	"testing"
)

// focusFieldAt lives on ConnectionBar and maps screen coordinates to form fields.
// With a small terminal (height 10) the dialog sits at y0=0, so the protocol
// field is on row 1, Host on row 3, Port on row 4, User on row 6, Pass on row 7.
func TestFocusFieldAt_ProtocolRow(t *testing.T) {
	bar := NewConnectionBar()
	bar = bar.focusFieldAt(20, 1, 60, 10)
	if got := bar.focused; got != fieldProtocol {
		t.Fatalf("expected focusProtocol after clicking protocol row, got %v", got)
	}
}

func TestFocusFieldAt_HostRow(t *testing.T) {
	bar := NewConnectionBar()
	bar = bar.focusFieldAt(20, 3, 60, 10)
	if got := bar.focused; got != fieldHost {
		t.Fatalf("expected focusHost after clicking host row, got %v", got)
	}
}

func TestFocusFieldAt_PortRow(t *testing.T) {
	bar := NewConnectionBar()
	bar = bar.focusFieldAt(20, 4, 60, 10)
	if got := bar.focused; got != fieldPort {
		t.Fatalf("expected focusPort after clicking port row, got %v", got)
	}
}

func TestFocusFieldAt_OutOfBoundsDoesNotChangeFocus(t *testing.T) {
	bar := NewConnectionBar()
	orig := bar.focused
	bar = bar.focusFieldAt(1000, 1000, 60, 10)
	if got := bar.focused; got != orig {
		t.Errorf("focus should remain unchanged, got %v", got)
	}
}
