// Package session models the focus session and its persistent state.
//
// A session can't be cheated by moving the clock: time is counted on the
// daemon's monotonic clock and there is no stored "end time" — only Duration and
// accumulated Elapsed, so the clock can neither shorten nor reset a session.
package session

import "time"

type Status string

const (
	StatusIdle    Status = "idle"
	StatusActive  Status = "active"
	StatusExpired Status = "expired"
)

type State struct {
	Status         Status        `json:"status"`
	StartedAt      time.Time     `json:"started_at"`
	Duration       time.Duration `json:"duration"`
	Elapsed        time.Duration `json:"elapsed"`
	LastCheckpoint time.Time     `json:"last_checkpoint"`
	BootID         string        `json:"boot_id"`
	Domains        []string      `json:"domains"`

	// Resolved once at session start; nftables reuses these and never re-resolves
	// (re-resolving mid-session would return /etc/hosts stubs).
	IPv4 []string `json:"ipv4,omitempty"`
	IPv6 []string `json:"ipv6,omitempty"`
}

func (s *State) Remaining() time.Duration {
	r := s.Duration - s.Elapsed
	if r < 0 {
		return 0
	}
	return r
}

func (s *State) IsActive() bool {
	return s.Status == StatusActive && s.Remaining() > 0
}
