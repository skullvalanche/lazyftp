package ui

import (
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// The filter's keys are the list's own, which [keys] does not reach.
var (
	keyFilterApply = key.NewBinding(key.WithKeys("enter"))
	keyFilterClear = key.NewBinding(key.WithKeys("esc"))
)

// button is something in a dialog that can be clicked. Clicking it presses the
// key, so both go through the same code.
type button struct {
	label string
	// chip draws it filled, as the menu bar's titles are; label then has a
	// space either side.
	chip  bool
	press tea.KeyPressMsg
	// prepare runs before the press, for a key that needs a field focused.
	prepare func(App) App
	// row and line make a list row clickable: it has no label, only the line of
	// the dialog it is on.
	row  func(App) (App, tea.Cmd)
	line int
}

// keyButton is a dialog button: a filled chip like the menu bar's titles,
// labelled with the key that also triggers it.
func keyButton(word string, b key.Binding) button {
	bound := b.Keys()[0]
	// ^o rather than ctrl+o, as the dialogs are narrow.
	shown := strings.Replace(bound, "ctrl+", "^", 1)
	return button{label: " " + word + " (" + shown + ") ", chip: true, press: keyPress(bound)}
}

// statusKeyButton is a status-bar control: bracketed text in the bar's own
// accent, not a filled chip like a dialog button.
func statusKeyButton(word string, b key.Binding) button {
	bound := b.Keys()[0]
	shown := strings.Replace(bound, "ctrl+", "^", 1)
	return button{label: "[ " + word + " (" + shown + ") ]", press: keyPress(bound)}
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
		if b.row != nil {
			continue
		}
		w := lipgloss.Width(b.label)
		if used > 0 && used+1+w > width {
			lines, line, used = append(lines, line), "", 0
		}
		if used > 0 {
			line, used = line+" ", used+1
		}
		drawn := style.Render(b.label)
		if b.chip {
			drawn = pill(colorMuted, strings.TrimSpace(b.label))
		}
		line, used = line+drawn, used+w
	}
	return strings.Join(append(lines, line), "\n")
}

// formButtonLayout lays the connection dialog's buttons out: the first (the
// primary action) across the full width, the rest in two equal columns below,
// with a blank line between rows so the chips don't touch.
func formButtonLayout(buttons []button, width int) string {
	draw := func(b button, w int) string {
		label := strings.TrimSpace(b.label)
		if b.chip {
			pad := max(0, w-lipgloss.Width(label)-2)
			left := pad / 2
			return pill(colorMuted, strings.Repeat(" ", left)+label+strings.Repeat(" ", pad-left))
		}
		return lipgloss.NewStyle().Foreground(colorAccent).Bold(true).Render(b.label)
	}

	col := (width - 2) / 2
	lines := []string{draw(buttons[0], width)}
	for i := 1; i < len(buttons); i += 2 {
		row := draw(buttons[i], col)
		if i+1 < len(buttons) {
			row += "  " + draw(buttons[i+1], col)
		}
		lines = append(lines, "", row)
	}
	return strings.Join(lines, "\n")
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
		return a.connBar.View(a.width), a.connButtons(), true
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
		return a.cancelling.View(a.width), a.cancelButtons(), true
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
	for _, b := range buttons {
		if b.row != nil {
			if y-oy == b.line && x > ox && x < ox+lipgloss.Width(view)-1 {
				return b, true
			}
			continue
		}
		// Buttons sit below the text, so only a label's last line counts: a
		// file name spelling one is not clickable.
		for row := len(lines) - 1; row >= 0; row-- {
			i := strings.LastIndex(lines[row], b.label)
			if i < 0 {
				continue
			}
			start := ox + ansi.StringWidth(lines[row][:i])
			if row == y-oy && x >= start && x < start+lipgloss.Width(b.label) {
				return b, true
			}
			break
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

func fileInfoButtons() []button { return []button{keyButton("Close", keyEsc)} }

func helpButtons() []button { return []button{keyButton("Close", keyEsc)} }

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

// press runs what a clicked button stands for.
func (a App) press(b button) (tea.Model, tea.Cmd) {
	if b.row != nil {
		return b.row(a)
	}
	a.lastClick = rowClick{}
	if b.prepare != nil {
		a = b.prepare(a)
	}
	return a.Update(b.press)
}

func (a App) connButtons() []button {
	c := a.connBar
	switch c.mode {
	case modeList, modeHistory:
		buttons := []button{keyButton("Edit", keyListEdit)}
		if c.mode == modeList && c.cursor < len(c.favorites) {
			buttons = append(buttons, keyButton("Delete", keyListDelete))
		}
		buttons = append(buttons, keyButton("Back", keyEsc))
		start, end := c.listWindow()
		for i := start; i < end; i++ {
			buttons = append(buttons, button{line: 1 + i - start, row: rowSelects(1 + i - start)})
		}
		return buttons
	case modeSave:
		buttons := []button{keyButton("Save", keySubmit), keyButton("Back", keyEsc)}
		if c.inputs[fieldPass].Value() != "" {
			buttons = append(buttons, button{label: "remember password", press: keyPress(keyToggleStore.Keys()[0])})
		}
		return buttons
	case modeReplace:
		return []button{keyButton("Replace", keyReplaceYes), keyButton("Back", keyReplaceNo)}
	}
	protocol := func(a App) App {
		a.connBar = a.connBar.blur()
		a.connBar.focused = fieldProtocol
		return a
	}
	return append(formButtons(),
		button{label: "◂", press: keyPress(keyProtocolPrev.Keys()[0]), prepare: protocol},
		button{label: "▸", press: keyPress(keyProtocolNext.Keys()[0]), prepare: protocol})
}

func formButtons() []button {
	return []button{
		keyButton("Connect", keySubmit),
		keyButton("Close", keyEsc),
		keyButton("Save", keySaveFavorite),
		keyButton("Favorites", keyFavorites),
		keyButton("Recent", keyHistory),
	}
}

// rowSelects moves the favorites cursor to a row; a second click on it in time
// connects, as Enter does.
func rowSelects(line int) func(App) (App, tea.Cmd) {
	return func(a App) (App, tea.Cmd) {
		bar, ok := a.connBar.clickRow(line)
		if !ok {
			return a, nil
		}
		a.connBar = bar
		last, now := a.lastClick, time.Now()
		name := strconv.Itoa(bar.cursor)
		if last.panel == focusConnectionBar && last.name == name && now.Sub(last.at) <= doubleClickWithin {
			a.lastClick = rowClick{}
			next, cmd := a.Update(keyPress(keySubmit.Keys()[0]))
			return next.(App), cmd
		}
		a.lastClick = rowClick{panel: focusConnectionBar, name: name, at: now}
		return a, nil
	}
}

func (a App) cancelButtons() []button {
	d := a.cancelling
	if d.confirm.ID != 0 {
		return []button{keyButton("Yes, cancel", keyCancelConfirm), keyButton("Back", keyEsc)}
	}
	buttons := []button{keyButton("Cancel selected", keyCancelPick), keyButton("Close", keyEsc)}
	start, end := d.listWindow()
	for i := start; i < end; i++ {
		line := 1 + i - start
		buttons = append(buttons, button{line: line, row: func(a App) (App, tea.Cmd) {
			if next, ok := a.cancelling.clickRow(line); ok {
				a.cancelling = &next
			}
			return a, nil
		}})
	}
	return buttons
}

// statusButtons are the status bar's: what ends a connection attempt or a
// filter.
func (a App) statusButtons() []button {
	switch {
	case a.quit != nil || a.pending != nil || a.hostKey != nil || len(a.conflicts) > 0:
		return nil
	case a.connecting:
		return []button{statusKeyButton("Cancel", keyEsc)}
	case a.dialogOpen() || a.focus == focusConnectionBar:
		return nil
	}
	p := a.focusedPanel()
	switch {
	case p == nil:
		return nil
	case p.Filtering():
		return []button{statusKeyButton("Apply", keyFilterApply), statusKeyButton("Clear", keyFilterClear)}
	case p.HasFilter():
		return []button{statusKeyButton("Clear", keyFilterClear)}
	}
	return nil
}
