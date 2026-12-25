package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/skullvalanche/stfu_ftp/internal/model"
)

// onlyLists is a server on which one folder exists besides the start one.
type onlyLists struct {
	stubClient
	ok string
}

func (c *onlyLists) List(path string) ([]model.FileInfo, error) {
	if path != c.ok {
		return nil, errors.New("no such folder")
	}
	return nil, nil
}

func TestConfiguredRemoteDir(t *testing.T) {
	for _, tc := range []struct{ want, exists, dir string }{
		{"", "", "/home/ana"},
		{"/srv/www", "/srv/www", "/srv/www"},
		{"www", "/home/ana/www", "/home/ana/www"},
		{"~/www", "/home/ana/www", "/home/ana/www"},
		{"~", "/home/ana", "/home/ana"},
		{"/gone", "", "/home/ana"},
	} {
		dir, note := configuredRemoteDir(&onlyLists{ok: tc.exists}, tc.want, "/home/ana")
		if dir != tc.dir {
			t.Errorf("%q: got %q, want %q", tc.want, dir, tc.dir)
		}
		if failed := tc.want == "/gone"; failed != strings.Contains(note, "/gone") {
			t.Errorf("%q: note %q", tc.want, note)
		}
	}
}

func TestConfiguredLocalDir(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	abs := filepath.Join(t.TempDir(), "x")
	start := filepath.Join(t.TempDir(), "start")
	for want, dir := range map[string]string{
		abs: abs, "~": home, "~/x": filepath.Join(home, "x"), "sub": filepath.Join(start, "sub"),
	} {
		if got := configuredLocalDir(want, start); got != dir {
			t.Errorf("%q: got %q, want %q", want, got, dir)
		}
	}
}

func TestDirsTravelThroughTheForm(t *testing.T) {
	bar := fillField(NewConnectionBar(), fieldHost, "nas.lan")
	bar = fillField(bar, fieldRemoteDir, " /srv/www ")
	bar = fillField(bar, fieldLocalDir, "~/site")
	conn := bar.current()
	if conn.RemoteDir != "/srv/www" || conn.LocalDir != "~/site" {
		t.Fatalf("saved %+v", conn)
	}
	filled := NewConnectionBar().fill(conn)
	msg := filled.connect()().(ConnectMsg)
	if msg.RemoteDir != "/srv/www" || msg.LocalDir != "~/site" {
		t.Fatalf("connects with %+v", msg)
	}
	// A connection without them must not inherit the last one's.
	conn.RemoteDir, conn.LocalDir = "", ""
	if m := filled.fill(conn).connect()().(ConnectMsg); m.RemoteDir != "" || m.LocalDir != "" {
		t.Fatalf("kept %+v", m)
	}
}

func TestConnectingOpensTheLocalDirAndRemembersBoth(t *testing.T) {
	local := t.TempDir()
	a, run := connectWith(t, connectedMsg{client: &stubClient{}, addr: "example.org:21", dir: "/srv", remoteDir: "/srv", localDir: local})
	if got := a.history[0]; got.RemoteDir != "/srv" || got.LocalDir != local {
		t.Errorf("history %+v", got)
	}
	var loaded []string
	for _, msg := range runAll(run) {
		if m, ok := msg.(LocalDirLoadedMsg); ok {
			loaded = append(loaded, m.Path)
		}
	}
	if len(loaded) != 1 || loaded[0] != local {
		t.Errorf("local loaded %q, want %q", loaded, local)
	}
}

func TestDirFieldsAreShownAndClickable(t *testing.T) {
	a := connApp()
	for label, field := range map[string]connField{"Remote:": fieldRemoteDir, "Local:": fieldLocalDir, "Key:": fieldKey, "Port:": fieldPort} {
		view := a.connBar.View(a.width)
		x, y := a.overlayOrigin(view)
		for _, line := range strings.Split(ansi.Strip(view), "\n") {
			if strings.Contains(line, label) {
				break
			}
			y++
		}
		if got := a.connBar.focusFieldAt(x+3, y, a.width, a.height).focused; got != field {
			t.Errorf("%s: focused %v, want %v", label, got, field)
		}
	}
}

// runAll gives what a command sends, opening one level of batch.
func runAll(run func() any) []any {
	batch, ok := run().(tea.BatchMsg)
	if !ok {
		return nil
	}
	var msgs []any
	for _, cmd := range batch {
		msgs = append(msgs, cmd())
	}
	return msgs
}
