// Command selfcontrol is the unprivileged TUI client for the daemon.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/u85858558/selfcontrol/internal/config"
	"github.com/u85858558/selfcontrol/internal/ipc"
	"github.com/u85858558/selfcontrol/internal/tui"
)

func main() {
	res := config.LoadResolved()

	client := ipc.NewClient()
	p := tea.NewProgram(tui.New(client, res), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "TUI error:", err)
		os.Exit(1)
	}
}
