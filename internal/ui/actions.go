package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// The methods here are what a key does, so that anything else offering the same
// action behaves the same way.

func (p Panel) startJump() (Panel, tea.Cmd) {
	p.jumping = true
	p.jumpInput.SetValue("")
	p.jumpInput.Focus()
	return p, nil
}

func (p Panel) startMkdir() (Panel, tea.Cmd) {
	p.creatingDir = true
	p.createInput.SetValue("")
	p.createInput.Focus()
	return p, nil
}

func (p Panel) startRename() (Panel, tea.Cmd) {
	item, ok := p.list.SelectedItem().(fileItem)
	if !ok {
		return p, nil
	}
	p.renaming = true
	p.renamingName = item.file.Name
	p.renameInput.SetValue(item.file.Name)
	p.renameInput.CursorEnd()
	p.renameInput.Focus()
	return p, nil
}

// startChmod does nothing on the local side.
func (p Panel) startChmod() (Panel, tea.Cmd) {
	if p.local {
		return p, nil
	}
	if !p.canChmod {
		return p, logCmd("permissions can only be changed over SFTP", LogError)
	}
	item, ok := p.list.SelectedItem().(fileItem)
	if !ok {
		return p, nil
	}
	p.chmodTargets, p.chmodKeep = nil, nil
	for _, f := range p.selectedFiles() {
		p.chmodTargets = append(p.chmodTargets, p.childPath(f.Name))
		p.chmodKeep = append(p.chmodKeep, f.Mode&specialBits)
	}
	p.chmodding = true
	prefill := ""
	if item.file.Mode != 0 {
		prefill = fmt.Sprintf("%03o", item.file.Mode.Perm())
	}
	p.chmodInput.SetValue(prefill)
	p.chmodInput.CursorEnd()
	p.chmodInput.Focus()
	return p, nil
}

func (p Panel) startDelete() (Panel, tea.Cmd) {
	files := p.selectedFiles()
	if len(files) == 0 {
		return p, nil
	}
	p.deleting = true
	p.deletingFiles = files
	return p, nil
}

// startFilter hands the list its own filter key: it has no other way in that
// also focuses the input.
func (p Panel) startFilter() (Panel, tea.Cmd) {
	var cmd tea.Cmd
	p.list, cmd = p.list.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	return p, cmd
}

func (p Panel) refresh() (Panel, tea.Cmd) {
	panel, path := p.title, p.path
	return p, func() tea.Msg {
		return NavigateMsg{Panel: panel, Path: path}
	}
}

func (p Panel) toggleMark() (Panel, tea.Cmd) {
	item, ok := p.list.SelectedItem().(fileItem)
	if !ok {
		return p, nil
	}
	name := item.file.Name
	p.marked[name] = !p.marked[name]
	if !p.marked[name] {
		delete(p.marked, name)
	}
	p.list.SetDelegate(fileDelegate{marked: p.marked})
	return p, nil
}

func (p Panel) transferSelected() (Panel, tea.Cmd) {
	files := p.selectedFiles()
	if len(files) == 0 {
		return p, nil
	}
	panel := p.title
	return p, func() tea.Msg {
		return TransferMsg{SourcePanel: panel, Files: files}
	}
}

func (p Panel) setSort(c sortColumn) (Panel, tea.Cmd) {
	p.sortBy = c
	p.sortDesc = false
	return p.resort()
}

func (p Panel) nextSort() (Panel, tea.Cmd) { return p.setSort(p.sortBy.next()) }

func (p Panel) flipSort() (Panel, tea.Cmd) {
	p.sortDesc = !p.sortDesc
	return p.resort()
}

func (p Panel) toggleHidden() (Panel, tea.Cmd) {
	p.showHidden = !p.showHidden
	return p.resort()
}

func (a App) showHelp() App {
	a.helpOpen, a.helpOffset = true, 0
	return a
}

func (a App) openConnect() App {
	a.focus = focusConnectionBar
	return a
}

func (a App) openFavorites() App {
	a = a.openConnect()
	a.connBar = a.connBar.openFavorites()
	return a
}

func (a App) openRecent() App {
	a = a.openConnect()
	a.connBar = a.connBar.openRecent()
	return a
}

// onPanel applies f to the focused file panel, if one has the focus.
func (a App) onPanel(f func(Panel) (Panel, tea.Cmd)) (App, tea.Cmd) {
	p := a.filePanel(a.focus)
	if p == nil {
		return a, nil
	}
	var cmd tea.Cmd
	*p, cmd = f(*p)
	return a, cmd
}
