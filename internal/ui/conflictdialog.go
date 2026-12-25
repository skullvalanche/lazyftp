package ui

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"
	"github.com/skullvalanche/stfu_ftp/internal/model"
	"github.com/skullvalanche/stfu_ftp/internal/transfer"
)

type conflictOutcome int

const (
	conflictStays conflictOutcome = iota
	conflictAbandoned
	conflictDone
)

// conflictDialog asks, before a batch is enqueued, about each of its entries
// that already exists at the destination. Nothing is enqueued until every one
// is answered.
type conflictDialog struct {
	batch   []transfer.Job
	dest    map[string]bool // the destination listing: name → isDir
	collide []int           // the colliding entries of batch, in order
	at      int             // the one being asked about
	all     bool            // apply the next overwrite or skip to every collision left
	dropped map[int]bool
	taken   map[string]bool // the names a rename may not pick
	fold    func(string) string
}

// newConflictDialog returns false when no entry of jobs is in dest.
func newConflictDialog(jobs []transfer.Job, dest []model.FileInfo) (conflictDialog, bool) {
	d := conflictDialog{batch: jobs, dest: map[string]bool{}, dropped: map[int]bool{}, taken: map[string]bool{}, fold: func(n string) string { return n }}
	if len(jobs) > 0 && jobs[0].Direction == transfer.Download {
		d.fold = transfer.Fold
	}
	for _, f := range dest {
		d.dest[d.fold(f.Name)] = f.IsDir()
		d.taken[d.fold(f.Name)] = true
	}
	for i, j := range jobs {
		key := d.fold(j.File.Name)
		d.taken[key] = true
		if _, ok := d.dest[key]; ok {
			d.collide = append(d.collide, i)
		} else {
			// A later entry that folds to the same name meets this one.
			d.dest[key] = j.File.IsDir()
		}
	}
	return d, len(d.collide) > 0
}

func (d conflictDialog) current() transfer.Job { return d.batch[d.collide[d.at]] }

// kind tells a folder that merges into an existing one from an entry whose
// type differs from what is in its way, which nothing may overwrite.
func (d conflictDialog) kind(i int) (merge, mismatch bool) {
	dir := d.batch[i].File.IsDir()
	mismatch = d.dest[d.fold(d.batch[i].File.Name)] != dir
	return dir && !mismatch, mismatch
}

func (d conflictDialog) Update(msg tea.KeyPressMsg) (conflictDialog, conflictOutcome) {
	switch {
	case key.Matches(msg, keyConflictAbandon):
		return d, conflictAbandoned
	case key.Matches(msg, keyConflictAll):
		d.all = !d.all
		return d, conflictStays
	}
	if !d.settle(d.collide[d.at], msg) {
		return d, conflictStays
	}
	// Apply to all goes on until an entry the answer does not fit; a rename
	// answers one entry.
	for d.at++; d.all && d.at < len(d.collide) && !key.Matches(msg, keyConflictRename); d.at++ {
		if !d.settle(d.collide[d.at], msg) {
			break
		}
	}
	if d.at == len(d.collide) {
		return d, conflictDone
	}
	return d, conflictStays
}

// settle answers entry i, and reports false when msg is no answer for it.
// The maps it writes are shared with the dialog's earlier copies, which App
// drops.
func (d conflictDialog) settle(i int, msg tea.KeyPressMsg) bool {
	merge, mismatch := d.kind(i)
	switch {
	case key.Matches(msg, keyConflictOverwrite) && !mismatch:
		d.batch[i].OnExisting = transfer.Overwrite
	case key.Matches(msg, keyConflictSkip) && merge:
		d.batch[i].OnExisting = transfer.Skip
	case key.Matches(msg, keyConflictSkip):
		d.dropped[i] = true
	case key.Matches(msg, keyConflictPerFile) && merge:
		d.batch[i].OnExisting = transfer.Ask
	case key.Matches(msg, keyConflictRename):
		name := transfer.FreeName(d.batch[i].File.Name, func(n string) bool { return d.taken[d.fold(n)] })
		d.taken[d.fold(name)] = true
		d.batch[i].DestName = name
	default:
		return false
	}
	return true
}

// jobs is the batch as answered, in its original order, without the skipped
// entries.
func (d conflictDialog) jobs() []transfer.Job {
	var jobs []transfer.Job
	for i, j := range d.batch {
		if !d.dropped[i] {
			jobs = append(jobs, j)
		}
	}
	return jobs
}

func (d conflictDialog) skipped() []transfer.Job {
	var jobs []transfer.Job
	for i, j := range d.batch {
		if d.dropped[i] {
			jobs = append(jobs, j)
		}
	}
	return jobs
}

func (d conflictDialog) View(maxWidth int) string {
	width := dialogWidth(maxWidth)
	inner := borderInteriorWidth(width)
	title, name := "File Exists", d.current().File.Name
	if d.current().File.IsDir() {
		title, name = "Folder Exists", name+"/"
	}
	format := "%s already exists."
	if _, mismatch := d.kind(d.collide[d.at]); mismatch && d.current().File.IsDir() {
		format = "%s: a file by that name is in the way."
	} else if mismatch {
		format = "%s: a folder by that name is in the way."
	}
	room := inner - runewidth.StringWidth(fmt.Sprintf(format, ""))
	body := fmt.Sprintf(format, runewidth.Truncate(printable(name), room, "..."))
	if box := d.box(); box != "" {
		body += "\n\n" + box
	}
	body += "\n\n" + buttonRow(conflictButtons(d.keys()), inner)
	return dialogBox(title, body, width)
}

// box is the "apply to all" line, empty when there is only one left to answer.
func (d conflictDialog) box() string {
	left := len(d.collide) - d.at
	if left <= 1 {
		return ""
	}
	mark := "[ ]"
	if d.all {
		mark = "[x]"
	}
	return fmt.Sprintf("%s apply to all %d", mark, left)
}

// keys are the answers the question takes, for the footer.
func (d conflictDialog) keys() []key.Binding {
	var keys []key.Binding
	merge, mismatch := d.kind(d.collide[d.at])
	if !mismatch {
		keys = append(keys, keyConflictOverwrite)
	}
	keys = append(keys, keyConflictSkip, keyConflictRename)
	if merge {
		keys = append(keys, keyConflictPerFile)
	}
	if len(d.collide)-d.at > 1 {
		keys = append(keys, keyConflictAll)
	}
	return append(keys, keyConflictAbandon)
}

// conflictPromptView is a job's question about what is already at q.Path.
// all is the state of its "apply to the rest of this folder" box.
func conflictPromptView(q transfer.ConflictMsg, all bool, maxWidth int) string {
	width := dialogWidth(maxWidth)
	inner := borderInteriorWidth(width)
	title := "File Exists"
	if q.Dir {
		title = "Folder Exists"
	}
	format := "%s already exists."
	switch {
	case q.Mismatch && q.Dir:
		format = "%s: a folder by that name is in the way."
	case q.Mismatch:
		format = "%s: a file by that name is in the way."
	}
	room := inner - runewidth.StringWidth(fmt.Sprintf(format, ""))
	body := fmt.Sprintf(format, runewidth.Truncate(printable(q.Path), room, "..."))
	if box := conflictPromptBox(q, all); box != "" {
		body += "\n\n" + box
	}
	body += "\n\n" + buttonRow(conflictButtons(conflictPromptKeys(q)), inner)
	return dialogBox(title, body, width)
}

func conflictPromptBox(q transfer.ConflictMsg, all bool) string {
	if !q.InFolder {
		return ""
	}
	if all {
		return "[x] apply to the rest of this folder"
	}
	return "[ ] apply to the rest of this folder"
}

func conflictPromptKeys(q transfer.ConflictMsg) []key.Binding {
	var keys []key.Binding
	if !q.Mismatch {
		keys = append(keys, keyConflictOverwrite)
	}
	keys = append(keys, keyConflictSkip, keyConflictRename)
	if q.InFolder {
		keys = append(keys, keyConflictRest)
	}
	return append(keys, keyConflictEscSkip, keyCancelTransfers)
}
