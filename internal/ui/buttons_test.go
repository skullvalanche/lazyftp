package ui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/skullvalanche/stfu_ftp/internal/config"
	"github.com/skullvalanche/stfu_ftp/internal/model"
	"github.com/skullvalanche/stfu_ftp/internal/transfer"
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

// Every dialog button is a filled chip with a space either side of its label,
// the same styling as the connection dialog and the menu bar's titles.
func TestAllDialogButtonsAreChips(t *testing.T) {
	lists := map[string][]button{
		"quit":      (quitDialog{n: 1}).buttons(),
		"quit now":  (quitDialog{n: 1, stopping: true}).buttons(),
		"host key":  hostKeyButtons(),
		"pending":   pendingButtons(),
		"file info": fileInfoButtons(),
		"help":      helpButtons(),
		"form":      formButtons(),
		"delete":    (Panel{deleting: true}).promptButtons(),
		"rename":    (Panel{renaming: true}).promptButtons(),
		"mkdir":     (Panel{creatingDir: true}).promptButtons(),
		"chmod":     (Panel{chmodding: true}).promptButtons(),
		"jump":      (Panel{jumping: true}).promptButtons(),
		"cancel":    (App{cancelling: &cancelDialog{}}).cancelButtons(),
		"conflict":  conflictButtons([]key.Binding{keyConflictOverwrite, keyConflictSkip}),
	}
	checked := 0
	check := func(name string, b button) {
		if b.row != nil {
			return
		}
		if !b.chip || !strings.HasPrefix(b.label, " ") || !strings.HasSuffix(b.label, " ") {
			t.Errorf("%s: %q is not a chip button", name, b.label)
		}
		checked++
	}
	for name, list := range lists {
		for _, b := range list {
			check(name, b)
		}
	}
	for name, b := range keyBindingMap {
		check("keyButton "+name, keyButton("X", *b))
	}
	if checked < 20 {
		t.Errorf("only %d buttons checked", checked)
	}
}

func TestClickHostKeyButtons(t *testing.T) {
	for label, want := range map[string]bool{" Trust (y) ": true, " Reject (n) ": false} {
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
	a, _ = click(t, a, " Stay (esc) ")
	if a.quit != nil {
		t.Fatal("still asking")
	}
}

func TestClickDeleteButtons(t *testing.T) {
	a := typed(mouseApp(120, 3), dKey)
	_, cmd := click(t, a, " Delete (enter) ")
	if cmd == nil {
		t.Fatal("no command")
	}
	if _, ok := cmd().(deleteMsg); !ok {
		t.Fatalf("%#v", cmd())
	}
	a, cmd = click(t, typed(mouseApp(120, 3), dKey), " Cancel (esc) ")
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
	click(t, a, " Trust (t) ")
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
		{"pending later", " Later (esc) ",
			func(a *App) { a.pending = &pendingDialog{jobs: []config.PendingJob{{Name: "x"}}} },
			func(a App) bool { return a.pending == nil }},
		{"pending discard", " Discard (d) ",
			func(a *App) { a.pending = &pendingDialog{jobs: []config.PendingJob{{Name: "x"}}} },
			func(a App) bool { return a.pending == nil }},
		{"file info", " Close (esc) ",
			func(a *App) { a.fileInfoOpen, a.fileInfoFile = true, model.FileInfo{Name: "x"} },
			func(a App) bool { return !a.fileInfoOpen }},
		{"help", " Close (esc) ",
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
	click(t, a, " Overwrite (o) ")
	if r, ok := replied(t, reply); !ok || r.Answer != transfer.AnswerOverwrite || !r.All {
		t.Fatalf("%+v %v", r, ok)
	}
}

func TestWheelScrollsHelp(t *testing.T) {
	a := mouseApp(80, 3)
	a, _ = send(a, tea.WindowSizeMsg{Width: 80, Height: 23})
	a.helpOpen = true
	if a = wheel(a, 40, 10, tea.MouseWheelDown); a.helpOffset == 0 {
		t.Fatal("did not scroll")
	}
}
