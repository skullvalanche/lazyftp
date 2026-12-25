package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// helpScreenLayout renders the full key reference, grouped by context, from
// the exact same bindings keys.go declares for the footer -- so the two
// cannot list a key differently. Every description starts at the same column
// across all sections, not just within one. The text is wrapped to the box's
// interior width and returned as lines, since the box shows a window onto them.
func helpScreenLayout(maxWidth, maxHeight int) (width, height int, lines []string) {
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(colorEmphasis)
	descStyle := lipgloss.NewStyle().Foreground(colorMuted)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(colorAccent)

	groups := helpGroups()
	keyW := 0
	for _, group := range groups {
		for _, b := range group {
			if b.Enabled() {
				keyW = max(keyW, lipgloss.Width(b.Help().Key))
			}
		}
	}

	var sections []string
	for i, group := range groups {
		var rows []string
		for _, b := range group {
			if !b.Enabled() {
				continue
			}
			h := b.Help()
			rows = append(rows, keyStyle.Render(h.Key+strings.Repeat(" ", keyW-lipgloss.Width(h.Key)))+
				" "+descStyle.Render(h.Desc))
		}
		title := titleStyle.Render(helpGroupTitles[i])
		sections = append(sections, title+"\n"+strings.Join(rows, "\n"))
	}
	body := strings.Join(sections, "\n\n")

	width = min(borderOuterWidth(lipgloss.Width(body)), max(maxWidth, 5))
	contentWidth := max(borderInteriorWidth(width), 1)
	wrapped := lipgloss.NewStyle().Width(contentWidth).Render(body)
	lines = strings.Split(wrapped, "\n")
	height = min(len(lines)+3, max(maxHeight, 4))
	return width, height, lines
}

// helpScrollMax is how far down the help text can be scrolled: zero when it all
// fits.
func helpScrollMax(maxWidth, maxHeight int) int {
	_, height, lines := helpScreenLayout(maxWidth, maxHeight)
	return max(0, len(lines)-(height-3))
}

func helpScreenView(maxWidth, maxHeight, offset int) string {
	width, height, lines := helpScreenLayout(maxWidth, maxHeight)
	visible := height - 3 // the borders and the button
	offset = max(0, min(offset, len(lines)-visible))

	title := "Help"
	if len(lines) > visible {
		title = fmt.Sprintf("Help %d%%", (offset+visible)*100/len(lines))
	}
	body := strings.Join(lines[offset:offset+visible], "\n") + "\n" + buttonRow(helpButtons(), borderInteriorWidth(width))
	return borderWithTitle(body, title, width, height, colorAccent)
}
