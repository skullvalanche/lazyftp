package ui

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/MawCeron/lazyftp/internal/client"
	"github.com/MawCeron/lazyftp/internal/shared"
	"github.com/charmbracelet/x/ansi"
)

func (a App) menuBarView() string {
	bar := lipgloss.NewStyle().Background(colorBarBg)
	style := bar.Foreground(colorPrimary)
	if !a.menuAvailable() {
		style = bar.Foreground(colorMuted)
	}
	titles := style.Render(" ")
	for i, title := range menuTitles {
		if i > 0 {
			titles += style.Render("  ")
		}
		if a.menu.open && a.menu.index == i {
			titles += style.Reverse(true).Render(title)
		} else {
			titles += style.Render(title)
		}
	}
	identity := pill(colorAccent, "lazyftp") + pill(colorMuted, a.version)
	return composeBar(colorBarBg, a.width, titles, identity)
}

// contextKeys are the answers to whatever is waiting for one: a dialog, a
// prompt or a filter. It is nil when nothing is.
func (a App) contextKeys() []key.Binding {
	var jumping, creatingDir, renaming, chmodding, deleting bool
	p := a.focusedPanel()
	if p != nil {
		jumping, creatingDir, renaming, chmodding, deleting = p.jumping, p.creatingDir, p.renaming, p.chmodding, p.deleting
	}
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
		jumping:      jumping,
		creatingDir:  creatingDir,
		renaming:     renaming,
		chmodding:    chmodding,
		deleting:     deleting,
	}
	if keys := km.ShortHelp(); len(keys) > 0 {
		return keys
	}
	if p != nil && p.Filtering() {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply filter")),
			key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear filter")),
		}
	}
	return nil
}

// statusBarView is the bottom line: the keys that answer what is on screen, or
// else the connection and what is marked.
func (a App) statusBarView() string {
	bar := lipgloss.NewStyle().Background(colorBarBg)
	muted := bar.Foreground(colorMuted)

	// A connection attempt keeps its pill and elapsed time beside its key.
	keys := a.contextKeys()
	abandonOnly := a.connecting && len(keys) == 1 && keys[0].Help() == keyCancelConnecting.Help()
	if keys != nil && !abandonOnly {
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
		hint = renderHints([]key.Binding{keyCancelConnecting}, a.width)
	case a.connected:
		leftPill = pill(colorSuccess, a.connProtocol.String())
		detail = bar.Foreground(colorPrimary).Render(fmt.Sprintf("  %s@%s", a.connUser, a.connAddr))
		hint = muted.Render("F10 menu ")
	default:
		leftPill = pill(colorMuted, "OFFLINE")
		hint = muted.Render("F10 menu ")
	}
	if p := a.focusedPanel(); p != nil && p.list.FilterState() == list.FilterApplied {
		detail += muted.Render("   esc clear filter")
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
	// is cut. A connection attempt's hint stays, as it is the only way out.
	room := a.width - lipgloss.Width(leftPill)
	if !a.connecting && lipgloss.Width(detail)+lipgloss.Width(marked)+lipgloss.Width(hint) > room {
		hint = ""
	}
	if lipgloss.Width(detail)+lipgloss.Width(marked)+lipgloss.Width(hint) > room {
		marked = ""
	}
	detail = ansi.Truncate(detail, max(0, room-lipgloss.Width(marked)-lipgloss.Width(hint)), "…")

	return composeBar(colorBarBg, a.width, leftPill+detail, marked+hint)
}
