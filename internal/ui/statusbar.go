package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/skullvalanche/stfu_ftp/internal/client"
	"github.com/skullvalanche/stfu_ftp/internal/shared"
)

func (a App) menuBarView() string {
	bar := lipgloss.NewStyle().Background(colorBarBg)
	titles := bar.Render(" ")
	for i, title := range menuTitles {
		if i > 0 {
			titles += bar.Render(" ")
		}
		switch {
		case !a.menuAvailable():
			titles += bar.Foreground(colorMuted).Render(" " + title + " ")
		case a.menu.open && a.menu.index == i:
			titles += pill(colorAccent, title)
		default:
			titles += pill(colorMuted, title)
		}
	}
	identity := pill(colorAccent, "stfu_ftp")
	// "dev" is a build from source: only a release carries a version pill.
	if a.version != "" && a.version != "dev" {
		identity += pill(colorMuted, a.version)
		// A long version string must not push the bar past the terminal.
		if lipgloss.Width(titles)+lipgloss.Width(identity) > a.width {
			identity = pill(colorAccent, "stfu_ftp")
		}
	}
	return composeBar(colorBarBg, a.width, titles, identity)
}

// contextKeys are the answers to whatever is waiting for one: a dialog, a
// prompt or a filter. It is nil when nothing is.
func (a App) contextKeys() []key.Binding {
	km := footerKeyMap{
		focus:        a.focus,
		connecting:   a.connecting,
		pending:      a.pending != nil,
		quitting:     a.quit != nil,
		stopping:     a.quit != nil && a.quit.stopping,
		cancelling:   a.cancelling != nil,
		confirming:   a.cancelling != nil && a.cancelling.confirm.ID != 0,
		helpOpen:     a.helpOpen,
		fileInfoOpen: a.fileInfoOpen,
		hostKey:      a.hostKey != nil,
		conflict:     a.conflictKeys(),
		barMode:      a.connBar.mode,
	}
	return km.ShortHelp()
}

// statusButtonsView draws the status bar's buttons.
func statusButtonsView(buttons []button) string {
	style := lipgloss.NewStyle().Background(colorBarBg).Foreground(colorAccent).Bold(true)
	var view string
	for _, b := range buttons {
		view += style.Render(b.label + " ")
	}
	return view
}

// statusButtonAt is the status bar button drawn at a screen position.
func (a App) statusButtonAt(x, y int) (button, bool) {
	if y != a.height-1 || a.tooSmall() {
		return button{}, false
	}
	line := ansi.Strip(a.statusBarView())
	for _, b := range a.statusButtons() {
		if i := strings.Index(line, b.label); i >= 0 {
			start := ansi.StringWidth(line[:i])
			if x >= start && x < start+lipgloss.Width(b.label) {
				return b, true
			}
		}
	}
	return button{}, false
}

// statusBarView is the bottom line: the keys that answer what is on screen, or
// else the connection and what is marked.
func (a App) statusBarView() string {
	bar := lipgloss.NewStyle().Background(colorBarBg)
	muted := bar.Foreground(colorMuted)

	// A connection attempt keeps its pill and elapsed time beside its key.
	keys := a.contextKeys()
	abandonOnly := a.connecting && len(keys) == 1 && keys[0].Help() == keyCancelConnecting.Help()
	if len(keys) > 0 && !abandonOnly {
		return composeBar(colorBarBg, a.width, renderHints(keys, a.width), "")
	}

	var leftPill, detail, hint string
	switch {
	case a.connecting:
		elapsed := time.Since(a.connectStart).Truncate(100 * time.Millisecond)
		leftPill = pill(colorAccent, a.spinner.View()+" CONNECTING")
		detail = muted.Render("  " + elapsed.String())
		if a.connProtocol == client.FTP {
			detail += muted.Foreground(colorError).Render("   plain FTP: not encrypted")
		}
	case a.connected:
		leftPill = pill(colorSuccess, a.connProtocol.String())
		detail = bar.Foreground(colorPrimary).Render(fmt.Sprintf("  %s@%s", a.connUser, a.connAddr))
	default:
		leftPill = pill(colorMuted, "OFFLINE")
	}
	if a.menuAvailable() {
		hint = muted.Render("F10 menu ")
	}
	buttons := a.statusButtons()
	if len(buttons) > 0 {
		hint = statusButtonsView(buttons)
	}

	var marked string
	files := append(a.local.markedFiles(), a.remote.markedFiles()...)
	if len(files) > 0 {
		var size int64
		for _, f := range files {
			if !f.IsDir() {
				size += f.Size
			}
		}
		marked = pill(colorMarked, fmt.Sprintf("%d MARKED", len(files))) + muted.Render(" "+shared.FormatSize(size)+"  ")
	}

	// Too narrow: the hint goes first, then the marked count, then the detail
	// is cut. Buttons stay, as they are the mouse's only way out.
	room := a.width - lipgloss.Width(leftPill)
	if len(buttons) == 0 && lipgloss.Width(detail)+lipgloss.Width(marked)+lipgloss.Width(hint) > room {
		hint = ""
	}
	if lipgloss.Width(detail)+lipgloss.Width(marked)+lipgloss.Width(hint) > room {
		marked = ""
	}
	detail = ansi.Truncate(detail, max(0, room-lipgloss.Width(marked)-lipgloss.Width(hint)), "…")

	return composeBar(colorBarBg, a.width, leftPill+detail, marked+hint)
}
