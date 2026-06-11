package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/u85858558/selfcontrol/internal/config"
)

func (m Model) keyEditMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.creatingList {
		switch msg.String() {
		case "esc":
			m.creatingList = false
			m.editInput.Blur()
			m.editInput.Reset()
			m.editErr = ""
			return m, nil
		case "enter":
			name := m.editInput.Value()
			if !m.cfg.CreateList(name) {
				m.editErr = "empty name or blocklist already exists"
				return m, nil
			}
			m.save()
			m.refreshLists()
			m.creatingList = false
			m.editInput.Blur()
			m.editInput.Reset()
			return m, nil
		}
		var cmd tea.Cmd
		m.editInput, cmd = m.editInput.Update(msg)
		return m, cmd
	}

	newRow := len(m.blocklists) // index of the synthetic "new blocklist" row
	switch msg.String() {
	case "esc", "q":
		m.screen = screenSetup
		m.editErr = ""
		return m, nil
	case "up":
		if m.editCursor > 0 {
			m.editCursor--
		}
		return m, nil
	case "down":
		if m.editCursor < newRow {
			m.editCursor++
		}
		return m, nil
	case "n":
		return m.startCreating()
	case "d":
		if m.editCursor < newRow {
			m.cfg.DeleteList(m.blocklists[m.editCursor])
			m.save()
			m.refreshLists()
		}
		return m, nil
	case "enter":
		if m.editCursor == newRow {
			return m.startCreating()
		}
		m.editList = m.blocklists[m.editCursor]
		m.screen = screenEditDomains
		m.editCursor = 0
		m.editErr = ""
		m.editInput.Reset()
		return m, m.editInput.Focus()
	}
	return m, nil
}

func (m Model) startCreating() (tea.Model, tea.Cmd) {
	m.creatingList = true
	m.editErr = ""
	m.editInput.Reset()
	return m, m.editInput.Focus()
}

// keyEditDomains: the input is always focused (for adding), so arrows navigate
// and ctrl+d deletes — they can't be plain letters.
func (m Model) keyEditDomains(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	domains := m.cfg.Blocklists[m.editList]

	switch msg.Type {
	case tea.KeyEsc:
		m.screen = screenEditMenu
		m.editErr = ""
		m.editInput.Blur()
		m.editInput.Reset()
		m.editCursor = 0
		return m, nil
	case tea.KeyUp:
		if m.editCursor > 0 {
			m.editCursor--
		}
		return m, nil
	case tea.KeyDown:
		if m.editCursor < len(domains)-1 {
			m.editCursor++
		}
		return m, nil
	case tea.KeyCtrlD:
		if len(domains) > 0 && m.editCursor < len(domains) {
			m.cfg.RemoveDomain(m.editList, domains[m.editCursor])
			m.save()
			if m.editCursor > 0 && m.editCursor >= len(m.cfg.Blocklists[m.editList]) {
				m.editCursor--
			}
		}
		return m, nil
	case tea.KeyEnter:
		if m.cfg.AddDomain(m.editList, m.editInput.Value()) {
			m.save()
			m.editInput.Reset()
		} else {
			m.editErr = "empty or duplicate domain"
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.editInput, cmd = m.editInput.Update(msg)
	return m, cmd
}

func (m *Model) save() {
	if m.savePath == "" {
		m.editErr = "nowhere to save config (no ~/.config)"
		return
	}
	if err := config.Save(m.cfg, m.savePath); err != nil {
		m.editErr = "save: " + err.Error()
		return
	}
	m.editErr = ""
}

func (m *Model) refreshLists() {
	m.blocklists = m.cfg.ListNames()
	for name := range m.selected {
		if _, ok := m.cfg.Blocklists[name]; !ok {
			delete(m.selected, name)
		}
	}
	if m.editCursor > len(m.blocklists) {
		m.editCursor = len(m.blocklists)
	}
	if m.cursor > len(m.blocklists) {
		m.cursor = len(m.blocklists)
	}
}
