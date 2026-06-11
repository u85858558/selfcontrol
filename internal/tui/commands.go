package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/u85858558/selfcontrol/internal/ipc"
)

type statusMsg struct {
	resp *ipc.Response
	err  error
}

type actionMsg struct {
	resp *ipc.Response
	err  error
}

type tickMsg struct{}

func tickEvery() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

func pollStatus(c *ipc.Client) tea.Cmd {
	return func() tea.Msg {
		resp, err := c.Send(ipc.Request{Command: ipc.CmdStatus})
		return statusMsg{resp: resp, err: err}
	}
}

func doStart(c *ipc.Client, dur time.Duration, domains []string) tea.Cmd {
	return func() tea.Msg {
		resp, err := c.Send(ipc.Request{
			Command:  ipc.CmdStart,
			Duration: dur,
			Domains:  domains,
		})
		return actionMsg{resp: resp, err: err}
	}
}

func doExtend(c *ipc.Client, dur time.Duration) tea.Cmd {
	return func() tea.Msg {
		resp, err := c.Send(ipc.Request{Command: ipc.CmdExtend, Duration: dur})
		return actionMsg{resp: resp, err: err}
	}
}
