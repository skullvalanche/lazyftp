package ui

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/MawCeron/lazyftp/internal/config"
	"github.com/MawCeron/lazyftp/internal/model"
	"github.com/MawCeron/lazyftp/internal/transfer"
)

func TestKeyPressMatchesItsBinding(t *testing.T) {
	for name, b := range keyBindingMap {
		for _, s := range b.Keys() {
			if !key.Matches(keyPress(s), *b) {
				t.Errorf("%s: %q does not match %q", name, s, keyPress(s).String())
			}
		}
	}
}

func TestClickHostKeyButtons(t *testing.T) {
	for label, want := range map[string]bool{"[ Trust (y) ]": true, "[ Reject (n) ]": false} {
		reply := make(chan bool, 1)
		a := mouseApp(120, 3)
		a, _ = send(a, hostKeyPromptMsg{reply: reply})
		a, _ = click(t, a, label)
		if got := <-reply; got != want || a.hostKey != nil {
			t.Errorf("%s: sent %v", label, got)
		}
	}
}

// A quit or conflict question lasts only while its transfers do.
func TestClickQuitStay(t *testing.T) {
	a, _, _ := withHeldUpload(t)
	a.width, a.height = 100, 30
	a.quit = &quitDialog{n: 1}
	a, _ = click(t, a, "[ Stay (esc) ]")
	if a.quit != nil {
		t.Fatal("still asking")
	}
}

func TestClickDeleteButtons(t *testing.T) {
	a := typed(mouseApp(120, 3), dKey)
	_, cmd := click(t, a, "[ Delete (enter) ]")
	if cmd == nil {
		t.Fatal("no command")
	}
	if _, ok := cmd().(deleteMsg); !ok {
		t.Fatalf("%#v", cmd())
	}
	a, cmd = click(t, typed(mouseApp(120, 3), dKey), "[ Cancel (esc) ]")
	if cmd != nil || a.local.deleting {
		t.Fatal("cancel did not just cancel")
	}
}

func TestClickRemappedButton(t *testing.T) {
	old := keyHostKeyTrust.Keys()
	defer keyHostKeyTrust.SetKeys(old...)
	ApplyKeyOverrides(map[string]string{"host_key_trust": "t"})
	reply := make(chan bool, 1)
	a := mouseApp(120, 3)
	a, _ = send(a, hostKeyPromptMsg{reply: reply})
	click(t, a, "[ Trust (t) ]")
	if !<-reply {
		t.Fatal("not trusted")
	}
}

func TestClickBesideButtonsDoesNothing(t *testing.T) {
	a, _, _ := withHeldUpload(t)
	a.width, a.height = 100, 30
	a.quit = &quitDialog{n: 1}
	a, _ = click(t, a, "is running")
	a, _ = send(a, tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
	if a.quit == nil {
		t.Fatal("the dialog closed")
	}
}

func TestClickClosesDialogs(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		open        func(a *App)
		closed      func(a App) bool
	}{
		{"pending later", "[ Later (esc) ]",
			func(a *App) { a.pending = &pendingDialog{jobs: []config.PendingJob{{Name: "x"}}} },
			func(a App) bool { return a.pending == nil }},
		{"pending discard", "(d) ]",
			func(a *App) { a.pending = &pendingDialog{jobs: []config.PendingJob{{Name: "x"}}} },
			func(a App) bool { return a.pending == nil }},
		{"file info", "[ Close (esc) ]",
			func(a *App) { a.fileInfoOpen, a.fileInfoFile = true, model.FileInfo{Name: "x"} },
			func(a App) bool { return !a.fileInfoOpen }},
		{"help", "[ Close (esc) ]",
			func(a *App) { a.helpOpen = true },
			func(a App) bool { return !a.helpOpen }},
	} {
		a := mouseApp(120, 3)
		tc.open(&a)
		a, _ = click(t, a, tc.label)
		if !tc.closed(a) {
			t.Errorf("%s: still open", tc.name)
		}
	}
}

func TestClickConflictAnswers(t *testing.T) {
	a, _, m := withHeldUpload(t)
	a.width, a.height = 100, 30
	reply := make(chan transfer.Reply, 1)
	a, _ = send(a, transfer.ConflictMsg{Job: m.Jobs()[0].ID, Path: "/srv/big.bin", InFolder: true, Reply: reply})
	a, _ = click(t, a, "[ ] apply to the rest of this folder")
	if !a.conflictAll {
		t.Fatal("box not ticked")
	}
	click(t, a, "(o) ]")
	if r, ok := replied(t, reply); !ok || r.Answer != transfer.AnswerOverwrite || !r.All {
		t.Fatalf("%+v %v", r, ok)
	}
}

func TestWheelScrollsHelp(t *testing.T) {
	a := mouseApp(80, 3)
	a, _ = send(a, tea.WindowSizeMsg{Width: 80, Height: 20})
	a.helpOpen = true
	if a = wheel(a, 40, 10, tea.MouseWheelDown); a.helpOffset == 0 {
		t.Fatal("did not scroll")
	}
}
