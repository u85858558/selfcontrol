package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/u85858558/selfcontrol/internal/session"
	"github.com/u85858558/selfcontrol/internal/tui/styles"
)

func (m Model) View() string {
	var body string
	switch m.screen {
	case screenSetup:
		body = m.viewSetup()
	case screenExtend:
		body = m.viewExtend()
	case screenEditMenu:
		body = m.viewEditMenu()
	case screenEditDomains:
		body = m.viewEditDomains()
	default:
		body = m.viewStatus()
	}
	return styles.Box.Render(body) + "\n"
}

func (m Model) viewStatus() string {
	var b strings.Builder
	b.WriteString(styles.Title.Render("● selfcontrol") + "\n\n")

	if m.connErr != nil {
		b.WriteString(styles.ErrText.Render("daemon unavailable") + "\n")
		b.WriteString(styles.Faint.Render(m.connErr.Error()) + "\n\n")
		b.WriteString(styles.Help.Render("q — quit"))
		return b.String()
	}
	if m.state == nil {
		b.WriteString(styles.Faint.Render("fetching status…") + "\n\n")
		b.WriteString(styles.Help.Render("q — quit"))
		return b.String()
	}

	switch m.state.Status {
	case session.StatusActive:
		b.WriteString(styles.Active.Render("BLOCKING ACTIVE") + "\n")
		b.WriteString(styles.Timer.Render(formatDuration(m.state.Remaining())+" remaining") + "\n\n")
		b.WriteString(m.viewDomains())
		b.WriteString("\n")
		b.WriteString(styles.Faint.Render("can't stop early — that's the whole point") + "\n")
		b.WriteString(styles.Help.Render("e — extend · q — quit"))
	case session.StatusExpired:
		b.WriteString(styles.Idle.Render("time's up — removing block…") + "\n\n")
		b.WriteString(styles.Help.Render("q — quit"))
	default:
		b.WriteString(styles.Idle.Render("no active session") + "\n\n")
		if len(m.blocklists) == 0 {
			b.WriteString(styles.Faint.Render("no blocklists in config") + "\n\n")
			b.WriteString(styles.Help.Render("q — quit"))
		} else {
			b.WriteString(styles.Help.Render("s — start session · q — quit"))
		}
	}
	return b.String()
}

func (m Model) viewDomains() string {
	n := len(m.state.Domains)
	if n == 0 {
		return ""
	}
	const max = 8
	var b strings.Builder
	b.WriteString(styles.Faint.Render(fmt.Sprintf("blocked domains: %d", n)) + "\n")
	for i, d := range m.state.Domains {
		if i >= max {
			b.WriteString(styles.Faint.Render(fmt.Sprintf("  …and %d more", n-max)) + "\n")
			break
		}
		b.WriteString(styles.Faint.Render("  • "+d) + "\n")
	}
	return b.String()
}

func (m Model) viewSetup() string {
	var b strings.Builder
	b.WriteString(styles.Title.Render("new session") + "\n\n")
	b.WriteString(styles.Faint.Render("select blocklists (space), ↑/↓ — navigate:") + "\n")

	b.WriteString(m.renderRow(0, checkbox(m.allSelected())+" All") + "\n")
	for i, name := range m.blocklists {
		mark := checkbox(m.selected[name])
		count := len(m.cfg.Blocklists[name])
		label := fmt.Sprintf("%s %s (%d)", mark, name, count)
		b.WriteString(m.renderRow(i+1, label) + "\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.Faint.Render("duration:") + "\n")
	b.WriteString(m.duration.View() + "\n\n")
	if m.actionErr != "" {
		b.WriteString(styles.ErrText.Render(m.actionErr) + "\n\n")
	}
	b.WriteString(styles.Help.Render("enter — start · e — edit lists · esc — back") + "\n")
	b.WriteString(m.viewConfigHint())
	return b.String()
}

func (m Model) renderRow(idx int, label string) string {
	if idx == m.cursor {
		return styles.Selected.Render("› " + label)
	}
	return styles.Item.Render("  " + label)
}

func checkbox(on bool) string {
	if on {
		return "[x]"
	}
	return "[ ]"
}

func (m Model) viewConfigHint() string {
	src := m.loadedFrom
	if m.savePath != "" {
		return styles.Faint.Render("config: " + src + "  (edits → " + m.savePath + ")")
	}
	return styles.Faint.Render("config: " + src + "  (nowhere to save — no ~/.config)")
}

func (m Model) viewEditMenu() string {
	var b strings.Builder
	b.WriteString(styles.Title.Render("blocklist editor") + "\n\n")

	for i, name := range m.blocklists {
		label := fmt.Sprintf("%s (%d)", name, len(m.cfg.Blocklists[name]))
		b.WriteString(m.renderEditRow(i, label) + "\n")
	}
	b.WriteString(m.renderEditRow(len(m.blocklists), "＋ new blocklist") + "\n\n")

	if m.creatingList {
		b.WriteString(styles.Faint.Render("new blocklist name:") + "\n")
		b.WriteString(m.editInput.View() + "\n\n")
		b.WriteString(styles.Help.Render("enter — create · esc — cancel"))
	} else {
		b.WriteString(styles.Help.Render("enter — open · n — new · d — delete list · esc — back"))
	}
	if m.editErr != "" {
		b.WriteString("\n" + styles.ErrText.Render(m.editErr))
	}
	b.WriteString("\n" + m.viewConfigHint())
	return b.String()
}

func (m Model) renderEditRow(idx int, label string) string {
	if idx == m.editCursor && !m.creatingList {
		return styles.Selected.Render("› " + label)
	}
	return styles.Item.Render("  " + label)
}

func (m Model) viewEditDomains() string {
	var b strings.Builder
	b.WriteString(styles.Title.Render("blocklist: "+m.editList) + "\n\n")

	domains := m.cfg.Blocklists[m.editList]
	if len(domains) == 0 {
		b.WriteString(styles.Faint.Render("(empty)") + "\n")
	}
	for i, d := range domains {
		if i == m.editCursor {
			b.WriteString(styles.Selected.Render("› "+d) + "\n")
		} else {
			b.WriteString(styles.Item.Render("  "+d) + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(styles.Faint.Render("add domain:") + "\n")
	b.WriteString(m.editInput.View() + "\n\n")
	if m.editErr != "" {
		b.WriteString(styles.ErrText.Render(m.editErr) + "\n\n")
	}
	b.WriteString(styles.Help.Render("enter — add · ↑/↓ — select · ctrl+d — delete · esc — back"))
	return b.String()
}

func (m Model) viewExtend() string {
	var b strings.Builder
	b.WriteString(styles.Title.Render("extend session") + "\n\n")
	if m.state != nil && m.state.IsActive() {
		b.WriteString(styles.Faint.Render(formatDuration(m.state.Remaining())+" remaining now") + "\n\n")
	}
	b.WriteString(styles.Faint.Render("extend by:") + "\n")
	b.WriteString(m.duration.View() + "\n\n")
	if m.actionErr != "" {
		b.WriteString(styles.ErrText.Render(m.actionErr) + "\n\n")
	}
	b.WriteString(styles.Help.Render("enter — extend · esc — back"))
	return b.String()
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d / time.Hour)
	m := int((d % time.Hour) / time.Minute)
	s := int((d % time.Minute) / time.Second)
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
