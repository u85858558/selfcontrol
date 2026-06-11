// Package blocker abstracts domain-blocking mechanisms. nftables is required,
// not optional: modern browsers default to DNS-over-HTTPS and ignore /etc/hosts.
package blocker

import "context"

// Target is what we block. Domains are resolved to IPs ONCE at session start
// (via Resolve), before any backend is applied, and reused on every re-apply.
// Otherwise hosts already answers the domain with 0.0.0.0, a fresh LookupIP
// returns the sink, and nftables ends up with an empty set — so IPs live here.
type Target struct {
	Domains []string
	IPv4    []string
	IPv6    []string
}

type Blocker interface {
	Name() string
	// Apply must be idempotent — the watchdog re-applies the same Target.
	Apply(ctx context.Context, t *Target) error
	Verify(ctx context.Context, t *Target) error
	Remove(ctx context.Context, t *Target) error
}

// Multi combines several backends into one.
type Multi struct {
	Backends []Blocker
}

func (m *Multi) Name() string { return "multi" }

func (m *Multi) Apply(ctx context.Context, t *Target) error {
	for _, b := range m.Backends {
		if err := b.Apply(ctx, t); err != nil {
			return err
		}
	}
	return nil
}

func (m *Multi) Verify(ctx context.Context, t *Target) error {
	for _, b := range m.Backends {
		if err := b.Verify(ctx, t); err != nil {
			return err
		}
	}
	return nil
}

func (m *Multi) Remove(ctx context.Context, t *Target) error {
	var firstErr error
	for _, b := range m.Backends {
		if err := b.Remove(ctx, t); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
