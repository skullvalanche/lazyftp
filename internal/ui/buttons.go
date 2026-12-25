package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// button is something in a dialog that can be clicked. Clicking it presses the
// key, so both go through the same code.
type button struct {
	label string
	press tea.KeyPressMsg
}

func keyButton(word string, b key.Binding) button {
	bound := b.Keys()[0]
	return button{label: "[ " + word + " (" + bound + ") ]", press: keyPress(bound)}
}

// helpButton takes its word from the binding's help text.
func helpButton(b key.Binding) button {
	word := b.Help().Desc
	first, size := utf8.DecodeRuneInString(word)
	return keyButton(string(unicode.ToUpper(first))+word[size:], b)
}

var namedKeys = map[string]rune{
	"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "space": tea.KeySpace,
	"backspace": tea.KeyBackspace, "delete": tea.KeyDelete, "insert": tea.KeyInsert,
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"home": tea.KeyHome, "end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
	"f1": tea.KeyF1, "f2": tea.KeyF2, "f3": tea.KeyF3, "f4": tea.KeyF4, "f5": tea.KeyF5, "f6": tea.KeyF6,
	"f7": tea.KeyF7, "f8": tea.KeyF8, "f9": tea.KeyF9, "f10": tea.KeyF10, "f11": tea.KeyF11, "f12": tea.KeyF12,
}

// keyPress is the key press a binding's key string stands for.
func keyPress(s string) tea.KeyPressMsg {
	var mod tea.KeyMod
	for prefix, m := range map[string]tea.KeyMod{"ctrl+": tea.ModCtrl, "alt+": tea.ModAlt, "shift+": tea.ModShift} {
		if rest, ok := strings.CutPrefix(s, prefix); ok && rest != "" {
			s, mod = rest, mod|m
		}
	}
	if code, ok := namedKeys[s]; ok {
		msg := tea.KeyPressMsg{Code: code, Mod: mod}
		if code == tea.KeySpace && mod == 0 {
			msg.Text = " "
		}
		return msg
	}
	code, _ := utf8.DecodeRuneInString(s)
	msg := tea.KeyPressMsg{Code: code, Mod: mod}
	if mod == 0 {
		msg.Text = s
	}
	return msg
}

// buttonRow lays the buttons side by side, wrapping between them.
func buttonRow(buttons []button, width int) string {
	style := lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	var lines []string
	line, used := "", 0
	for _, b := range buttons {
		w := lipgloss.Width(b.label)
		if used > 0 && used+1+w > width {
			lines, line, used = append(lines, line), "", 0
		}
		if used > 0 {
			line, used = line+" ", used+1
		}
		line, used = line+style.Render(b.label), used+w
	}
	return strings.Join(append(lines, line), "\n")
}

// activeDialog is the dialog on screen and what can be clicked in it. render
// draws what this returns, so the two cannot disagree about which is on top.
func (a App) activeDialog() (view string, buttons []button, ok bool) {
	if a.focus == focusConnectionBar || a.helpOpen {
		switch {
		// A connection waits on the host key, and the connection dialog is
		// where every connection starts, so questions win over it.
		case a.quit != nil:
			return a.quit.View(a.width), a.quit.buttons(), true
		case a.hostKey != nil:
			return hostKeyView(*a.hostKey, a.width), hostKeyButtons(), true
		case len(a.conflicts) > 0 && !a.helpOpen:
			view, buttons = a.conflictView()
			return view, buttons, true
		case a.helpOpen:
			// Capped to the blank canvas, so the bars stay clear.
			_, panelH, bottomH := a.heights()
			return helpScreenView(a.width, panelH+bottomH, a.helpOffset), helpButtons(), true
		}
		return a.connBar.View(a.width), nil, true
	}

	switch p := a.promptPanel(); {
	// The quit dialog takes the keys before the pending one does.
	case a.quit != nil:
		return a.quit.View(a.width), a.quit.buttons(), true
	case a.pending != nil:
		return a.pending.View(a.width), pendingButtons(), true
	case p != nil && a.hostKey == nil && a.cancelling == nil && a.enqueueing == nil && len(a.conflicts) == 0:
		view, _ = p.promptView(a.width)
		return view, p.promptButtons(), true
	case a.fileInfoOpen:
		return fileInfoView(a.fileInfoFile, a.width), fileInfoButtons(), true
	case a.hostKey != nil:
		return hostKeyView(*a.hostKey, a.width), hostKeyButtons(), true
	case a.cancelling != nil:
		return a.cancelling.View(a.width), nil, true
	case a.enqueueing != nil:
		buttons = conflictButtons(a.enqueueing.keys())
		if box := a.enqueueing.box(); box != "" {
			buttons = append(buttons, button{label: box, press: keyPress(keyConflictAll.Keys()[0])})
		}
		return a.enqueueing.View(a.width), buttons, true
	case len(a.conflicts) > 0:
		view, buttons = a.conflictView()
		return view, buttons, true
	}
	return "", nil, false
}

// conflictView is a running job's question, with its box clickable too.
func (a App) conflictView() (string, []button) {
	q := a.conflicts[0]
	buttons := conflictButtons(conflictPromptKeys(q))
	if box := conflictPromptBox(q, a.conflictAll); box != "" {
		buttons = append(buttons, button{label: box, press: keyPress(keyConflictRest.Keys()[0])})
	}
	return conflictPromptView(q, a.conflictAll, a.width), buttons
}

// buttonAt is the button drawn at a screen position.
func (a App) buttonAt(view string, buttons []button, x, y int) (button, bool) {
	ox, oy := a.overlayOrigin(view)
	lines := strings.Split(ansi.Strip(view), "\n")
	if y < oy || y >= oy+len(lines) {
		return button{}, false
	}
	line := lines[y-oy]
	for _, b := range buttons {
		if i := strings.Index(line, b.label); i >= 0 {
			start := ox + ansi.StringWidth(line[:i])
			if x >= start && x < start+lipgloss.Width(b.label) {
				return b, true
			}
		}
	}
	return button{}, false
}

func (d quitDialog) buttons() []button {
	if d.stopping {
		return []button{keyButton("Quit now", keyQuitNow)}
	}
	return []button{keyButton("Quit", keyQuitConfirm), keyButton("Stay", keyQuitStay)}
}

func hostKeyButtons() []button {
	return []button{keyButton("Trust", keyHostKeyTrust), keyButton("Reject", keyHostKeyReject)}
}

func pendingButtons() []button {
	return []button{helpButton(keyPendingRequeue), helpButton(keyPendingDiscard), helpButton(keyPendingLater)}
}

func conflictButtons(keys []key.Binding) []button {
	buttons := make([]button, len(keys))
	for i, k := range keys {
		buttons[i] = helpButton(k)
	}
	return buttons
}

func fileInfoButtons() []button { return []button{keyButton("Close", keyCancelFileInfo)} }

func helpButtons() []button { return []button{keyButton("Close", keyCancelHelp)} }

func (p Panel) promptButtons() []button {
	var confirm, cancel key.Binding
	switch {
	case p.jumping:
		confirm, cancel = keyJumpGo, keyJumpCancel
	case p.creatingDir:
		confirm, cancel = keyMkdirConfirm, keyMkdirCancel
	case p.renaming:
		confirm, cancel = keyRenameConfirm, keyRenameCancel
	case p.chmodding:
		confirm, cancel = keyChmodConfirm, keyChmodCancel
	case p.deleting:
		confirm, cancel = keyDeleteConfirm, keyDeleteCancel
	default:
		return nil
	}
	return []button{helpButton(confirm), helpButton(cancel)}
}
