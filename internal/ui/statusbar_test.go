package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/skullvalanche/stfu_ftp/internal/client"
	"github.com/skullvalanche/stfu_ftp/internal/model"
	"github.com/skullvalanche/stfu_ftp/internal/shared"
)

func screenLines(a App) []string {
	return strings.Split(ansi.Strip(a.render()), "\n")
}

func lastLine(a App) string {
	lines := screenLines(a)
	return lines[len(lines)-1]
}

func TestBarsLayout(t *testing.T) {
	lines := screenLines(mouseApp(120, 3))
	if len(lines) != 30 {
		t.Fatalf("%d lines", len(lines))
	}
	for _, want := range []string{" File   Selection   Transfer   View   Help ", "stfu_ftp "} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("top line lacks %q: %q", want, lines[0])
		}
	}
	if strings.Contains(lines[0], " dev ") || strings.HasSuffix(strings.TrimRight(lines[0], " "), " dev") {
		t.Errorf("top line shows a dev version pill: %q", lines[0])
	}
	last := lines[29]
	if !strings.Contains(last, "OFFLINE") || !strings.Contains(last, "F10 menu") || strings.Contains(last, "mark") {
		t.Errorf("status bar: %q", last)
	}
}

func TestStatusBarMarkedSize(t *testing.T) {
	a := mouseApp(120, 3)
	a.local, _ = a.local.WithFiles([]model.FileInfo{{Name: "a", Size: 1024}, {Name: "b", Size: 2048}}, "/home/me")
	a.local.marked["a"], a.local.marked["b"] = true, true
	line := lastLine(a)
	if !strings.Contains(line, "2 MARKED") || !strings.Contains(line, shared.FormatSize(3072)) {
		t.Fatalf("status bar: %q", line)
	}
}

func TestStatusBarShowsDialogKeys(t *testing.T) {
	a := mouseApp(120, 3)
	a.quit = &quitDialog{n: 1}
	if line := lastLine(a); !strings.Contains(line, "enter") || !strings.Contains(line, "stay") {
		t.Fatalf("status bar: %q", line)
	}
}

func TestStatusBarFilterApplied(t *testing.T) {
	a := mouseApp(120, 3)
	a.local.list.SetFilterText("file")
	if line := lastLine(a); !strings.Contains(line, "[ Clear (esc) ]") {
		t.Fatalf("status bar: %q", line)
	}
}

func TestStatusBarNarrowKeepsState(t *testing.T) {
	a := mouseApp(60, 3)
	a.connected, a.connProtocol = true, client.SFTP
	a.connUser, a.connAddr = "user", strings.Repeat("h", 50)
	a.local.marked["lfile00"] = true
	line := lastLine(a)
	if !strings.Contains(line, client.SFTP.String()) || lipgloss.Width(line) != 60 {
		t.Fatalf("width %d: %q", lipgloss.Width(line), line)
	}
}
