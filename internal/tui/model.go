// Package tui is the Bubble Tea client. It has no privileges — it sends commands
// to the daemon and shows state; list edits affect the NEXT session, not the
// active one (the daemon holds the active session's domains and ignores config).
package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/u85858558/selfcontrol/internal/config"
	"github.com/u85858558/selfcontrol/internal/ipc"
	"github.com/u85858558/selfcontrol/internal/session"
)

type screen int

const (
	screenStatus screen = iota
	screenSetup
	screenExtend
	screenEditMenu
	screenEditDomains
)

type Model struct {
	client     *ipc.Client
	cfg        *config.Config
	savePath   string
	loadedFrom string

	screen  screen
	state   *session.State
	connErr error

	blocklists []string
	cursor     int // 0 = the synthetic "All" row, 1..N = blocklists[cursor-1]
	selected   map[string]bool
	duration   textinput.Model
	actionErr  string

	editCursor   int
	editList     string
	creatingList bool
	editInput    textinput.Model
	editErr      string
}

func New(client *ipc.Client, res *config.Resolved) Model {
	dur := textinput.New()
	dur.Placeholder = "e.g. 45m or 1h30m"
	dur.CharLimit = 16
	dur.Width = 24

	edit := textinput.New()
	edit.Placeholder = "domain or blocklist name"
	edit.CharLimit = 64
	edit.Width = 32

	cfg := res.Config
	selected := map[string]bool{}
	if cfg.DefaultBlocklist != "" {
		if _, ok := cfg.Blocklists[cfg.DefaultBlocklist]; ok {
			selected[cfg.DefaultBlocklist] = true
		}
	}

	return Model{
		client:     client,
		cfg:        cfg,
		savePath:   res.SavePath,
		loadedFrom: res.LoadedFrom,
		screen:     screenStatus,
		blocklists: cfg.ListNames(),
		selected:   selected,
		duration:   dur,
		editInput:  edit,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(pollStatus(m.client), tickEvery())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		return m, tea.Batch(pollStatus(m.client), tickEvery())

	case statusMsg:
		if msg.err != nil {
			m.connErr = msg.err
		} else {
			m.connErr = nil
			m.state = msg.resp.State
		}
		return m, nil

	case actionMsg:
		return m.handleAction(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m.forwardToInput(msg)
}

func (m Model) forwardToInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.screen {
	case screenSetup, screenExtend:
		m.duration, cmd = m.duration.Update(msg)
	case screenEditMenu, screenEditDomains:
		m.editInput, cmd = m.editInput.Update(msg)
	}
	return m, cmd
}

func (m Model) handleAction(msg actionMsg) (tea.Model, tea.Cmd) {
	switch {
	case msg.err != nil:
		m.actionErr = "daemon: " + msg.err.Error()
	case !msg.resp.OK:
		m.actionErr = msg.resp.Error
		if msg.resp.State != nil {
			m.state = msg.resp.State
		}
	default:
		m.actionErr = ""
		m.state = msg.resp.State
		m.screen = screenStatus
		m.duration.Reset()
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}
	switch m.screen {
	case screenStatus:
		return m.keyStatus(msg)
	case screenSetup:
		return m.keySetup(msg)
	case screenExtend:
		return m.keyExtend(msg)
	case screenEditMenu:
		return m.keyEditMenu(msg)
	case screenEditDomains:
		return m.keyEditDomains(msg)
	}
	return m, nil
}

func (m Model) keyStatus(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	active := m.state != nil && m.state.IsActive()
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "s":
		if !active && len(m.blocklists) > 0 {
			m.screen = screenSetup
			m.actionErr = ""
			m.cursor = 0
			m.duration.Reset()
			return m, m.duration.Focus()
		}
	case "e":
		if active {
			m.screen = screenExtend
			m.actionErr = ""
			m.duration.Reset()
			return m, m.duration.Focus()
		}
	}
	return m, nil
}

func (m Model) keySetup(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenStatus
		m.actionErr = ""
		return m, nil
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil
	case "down":
		if m.cursor < len(m.blocklists) { // N+1 rows (0 = "All")
			m.cursor++
		}
		return m, nil
	case " ":
		m.toggleAtCursor()
		return m, nil
	case "e":
		m.screen = screenEditMenu
		m.editCursor = 0
		m.creatingList = false
		m.editErr = ""
		m.editInput.Blur()
		m.editInput.Reset()
		return m, nil
	case "enter":
		domains := m.domainsForSelected()
		if len(domains) == 0 {
			m.actionErr = "select at least one blocklist (space)"
			return m, nil
		}
		dur, err := time.ParseDuration(m.duration.Value())
		if err != nil || dur <= 0 {
			m.actionErr = "couldn't parse duration — e.g. 45m, 1h30m"
			return m, nil
		}
		return m, doStart(m.client, dur, domains)
	}

	var cmd tea.Cmd
	m.duration, cmd = m.duration.Update(msg)
	return m, cmd
}

func (m Model) keyExtend(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenStatus
		m.actionErr = ""
		return m, nil
	case "enter":
		dur, err := time.ParseDuration(m.duration.Value())
		if err != nil || dur <= 0 {
			m.actionErr = "couldn't parse duration — e.g. 15m, 1h"
			return m, nil
		}
		return m, doExtend(m.client, dur)
	}

	var cmd tea.Cmd
	m.duration, cmd = m.duration.Update(msg)
	return m, cmd
}

// toggleAtCursor toggles the blocklist under the cursor; on the "All" row it
// selects or clears every blocklist.
func (m *Model) toggleAtCursor() {
	if m.cursor == 0 {
		target := !m.allSelected()
		for _, name := range m.blocklists {
			m.selected[name] = target
		}
		return
	}
	name := m.blocklists[m.cursor-1]
	m.selected[name] = !m.selected[name]
}

func (m Model) allSelected() bool {
	if len(m.blocklists) == 0 {
		return false
	}
	for _, name := range m.blocklists {
		if !m.selected[name] {
			return false
		}
	}
	return true
}

func (m Model) domainsForSelected() []string {
	seen := map[string]bool{}
	var out []string
	for _, name := range m.blocklists {
		if !m.selected[name] {
			continue
		}
		for _, d := range m.cfg.Blocklists[name] {
			if !seen[d] {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	return out
}
