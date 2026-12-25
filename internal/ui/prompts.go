package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
)

const (
	promptContentWidth = 50
	promptNames        = 5
)

// promptOpen is true while the panel is waiting for an answer in a dialog.
// A filter being typed stays in the panel and does not count.
func (p Panel) promptOpen() bool {
	return p.jumping || p.creatingDir || p.renaming || p.chmodding || p.deleting
}

// closePrompts abandons whatever question the panel is waiting on.
func (p Panel) closePrompts() Panel {
	p.jumping, p.creatingDir, p.renaming, p.chmodding, p.deleting = false, false, false, false, false
	return p
}

// promptPanel is the panel whose question is on screen, if one is.
func (a *App) promptPanel() *Panel {
	switch {
	case a.local.promptOpen():
		return &a.local
	case a.remote.promptOpen():
		return &a.remote
	}
	return nil
}

func (p Panel) promptView(maxWidth int) (string, bool) {
	width := modalContentWidth(promptContentWidth, maxWidth)
	fit := func(s string, room int) string { return runewidth.Truncate(printable(s), max(1, room), "...") }
	// The box is a copy's to resize: the input keeps its own width otherwise.
	input := func(label string, in interface {
		SetWidth(int)
		View() string
	}) string {
		in.SetWidth(max(1, width-2))
		return label + "\n\n" + in.View()
	}

	var title, body string
	switch {
	case p.jumping:
		title, body = "Go to path", input("Path on "+p.title+":", &p.jumpInput)
	case p.creatingDir:
		title, body = "New folder", input("Name of the new folder on "+p.title+":", &p.createInput)
	case p.renaming:
		title, body = "Rename", input(fit("New name for "+p.renamingName, width-1)+":", &p.renameInput)
	case p.chmodding:
		title, body = "Permissions", input("Octal mode on "+p.title+":", &p.chmodInput)
	case p.deleting:
		title = "Delete"
		if files := p.deletingFiles; len(files) == 1 {
			room := width - len(`Delete "" from ?`) - len(p.title)
			body = fmt.Sprintf("Delete \"%s\" from %s?", fit(files[0].Name, room), p.title)
		} else {
			lines := []string{fmt.Sprintf("Delete %d items from %s?", len(files), p.title), ""}
			for _, f := range files[:min(len(files), promptNames)] {
				lines = append(lines, "  "+fit(f.Name, width-2))
			}
			if more := len(files) - promptNames; more > 0 {
				lines = append(lines, fmt.Sprintf("  …and %d more", more))
			}
			body = strings.Join(lines, "\n")
		}
	default:
		return "", false
	}
	body = lipgloss.NewStyle().Width(width).Render(body + "\n\n" + buttonRow(p.promptButtons(), width))
	return dialogBox(title+" — "+p.title, body, borderOuterWidth(width)), true
}
