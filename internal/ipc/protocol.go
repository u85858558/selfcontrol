// Package ipc defines the protocol between the TUI client and the root daemon.
// Key invariant: the daemon rejects Stop while a session is active — a block
// can't be lifted early.
package ipc

import (
	"time"

	"github.com/u85858558/selfcontrol/internal/session"
)

const SocketPath = "/run/selfcontrol.sock"

type Command string

const (
	CmdStatus Command = "status"
	CmdStart  Command = "start"
	CmdStop   Command = "stop"
	CmdExtend Command = "extend"
)

type Request struct {
	Command  Command       `json:"command"`
	Duration time.Duration `json:"duration,omitempty"`
	Domains  []string      `json:"domains,omitempty"`
}

type Response struct {
	OK    bool           `json:"ok"`
	Error string         `json:"error,omitempty"`
	State *session.State `json:"state,omitempty"`
}
