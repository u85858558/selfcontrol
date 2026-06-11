// Package daemon is the root process that applies and guards the block.
//
// Time model: Elapsed only ever grows via the monotonic delta in advanceElapsed,
// so `date -s` can't shorten a session and downtime doesn't count (the timer is
// paused) — both favor self-control: a reboot can't wait out a session.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/u85858558/selfcontrol/internal/blocker"
	"github.com/u85858558/selfcontrol/internal/session"
)

const tickInterval = 10 * time.Second

type Daemon struct {
	store   *session.Store
	blocker blocker.Blocker

	mu    sync.Mutex
	state *session.State

	// Monotonic anchor for Elapsed growth in the current run; resets on every
	// start, so the accumulated total lives in state.Elapsed.
	monoStart time.Time
}

func New(store *session.Store, b blocker.Blocker) *Daemon {
	return &Daemon{
		store:     store,
		blocker:   b,
		state:     &session.State{Status: session.StatusIdle},
		monoStart: time.Now(),
	}
}

// Restore must run exactly once before the server and Run, or an incoming
// command could clobber the loaded state.
func (d *Daemon) Restore(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	st, err := d.store.Load()
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}
	d.state = st
	d.monoStart = time.Now()

	switch st.Status {
	case session.StatusActive, session.StatusExpired:
		if st.Remaining() == 0 {
			d.state.Status = session.StatusExpired
			d.finishLocked(ctx)
			return d.saveLocked()
		}
		// Re-apply from the SAVED IPs (after a reboot nftables is cleared);
		// re-resolving could return placeholders. Continue from saved Elapsed.
		d.state.Status = session.StatusActive
		target := targetFromState(d.state)
		if err := d.blocker.Apply(ctx, target); err != nil {
			log.Printf("restore block: %v (watchdog will retry)", err)
		} else {
			log.Printf("session restored: %s remaining", d.state.Remaining().Round(time.Second))
		}
		return d.saveLocked()
	default:
		return nil
	}
}

func (d *Daemon) Run(ctx context.Context) error {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return d.checkpoint()
		case <-ticker.C:
			d.tick(ctx)
		}
	}
}

func (d *Daemon) tick(ctx context.Context) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.state.Status != session.StatusActive && d.state.Status != session.StatusExpired {
		return
	}

	d.advanceElapsed()

	if d.state.Remaining() == 0 {
		d.state.Status = session.StatusExpired
		d.finishLocked(ctx)
		_ = d.saveLocked()
		return
	}

	target := targetFromState(d.state)
	if err := d.blocker.Verify(ctx, target); err != nil {
		log.Printf("watchdog: block tampered (%v) — restoring", err)
		if err := d.blocker.Apply(ctx, target); err != nil {
			log.Printf("watchdog: restore failed: %v", err)
		}
	}
	_ = d.saveLocked()
}

func (d *Daemon) checkpoint() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.advanceElapsed()
	return d.saveLocked()
}

// Start resolves domains (before Apply, outside the mutex), applies the block and
// starts the timer.
func (d *Daemon) Start(ctx context.Context, duration time.Duration, domains []string) (*session.State, error) {
	if duration <= 0 {
		return nil, errors.New("session duration must be positive")
	}
	if len(domains) == 0 {
		return nil, errors.New("domain list is empty")
	}

	target := blocker.Resolve(ctx, nil, domains)

	d.mu.Lock()
	defer d.mu.Unlock()

	d.advanceElapsed()
	if d.state.IsActive() {
		return d.snapshotLocked(), errors.New("session already active")
	}

	now := time.Now()
	d.state = &session.State{
		Status:    session.StatusActive,
		StartedAt: now,
		Duration:  duration,
		Domains:   target.Domains,
		IPv4:      target.IPv4,
		IPv6:      target.IPv6,
	}
	d.monoStart = now

	if err := d.blocker.Apply(ctx, target); err != nil {
		// Roll back a partial apply, else an orphaned immutable block stays that
		// nobody removes while idle. Remove is idempotent per backend.
		_ = d.blocker.Remove(ctx, target)
		d.state = &session.State{Status: session.StatusIdle}
		return d.snapshotLocked(), fmt.Errorf("apply block: %w", err)
	}
	_ = d.saveLocked()
	log.Printf("session started: %d domains for %s", len(target.Domains), duration)
	return d.snapshotLocked(), nil
}

// Stop is REJECTED while time remains — the whole point. Once expired it clears
// any block still in place.
func (d *Daemon) Stop(ctx context.Context) (*session.State, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.advanceElapsed()
	if d.state.IsActive() {
		return d.snapshotLocked(), fmt.Errorf(
			"session is locked for another %s — can't stop early",
			d.state.Remaining().Round(time.Second))
	}
	if d.state.Status == session.StatusExpired {
		d.finishLocked(ctx)
		_ = d.saveLocked()
	}
	return d.snapshotLocked(), nil
}

func (d *Daemon) Extend(ctx context.Context, extra time.Duration) (*session.State, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.advanceElapsed()
	if !d.state.IsActive() {
		return d.snapshotLocked(), errors.New("no active session to extend")
	}
	if extra <= 0 {
		return d.snapshotLocked(), errors.New("extension must be positive")
	}
	d.state.Duration += extra
	_ = d.saveLocked()
	return d.snapshotLocked(), nil
}

func (d *Daemon) Status() *session.State {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.advanceElapsed()
	return d.snapshotLocked()
}

func (d *Daemon) advanceElapsed() {
	now := time.Now()
	if d.state.Status == session.StatusActive {
		d.state.Elapsed += now.Sub(d.monoStart)
		// Flip to Expired immediately (no I/O) so Stop/Status between ticks see a
		// consistent picture; removing the block is left to tick/finishLocked.
		if d.state.Remaining() == 0 {
			d.state.Status = session.StatusExpired
		}
	}
	d.monoStart = now
}

func (d *Daemon) finishLocked(ctx context.Context) {
	target := targetFromState(d.state)
	if err := d.blocker.Remove(ctx, target); err != nil {
		log.Printf("remove block failed, will retry later: %v", err)
		return
	}
	log.Println("session finished, block removed")
	d.state = &session.State{Status: session.StatusIdle}
	d.monoStart = time.Now()
}

func (d *Daemon) saveLocked() error {
	d.state.LastCheckpoint = time.Now()
	if bid, err := session.CurrentBootID(); err == nil {
		d.state.BootID = bid
	}
	if err := d.store.Save(d.state); err != nil {
		log.Printf("save state: %v", err)
		return err
	}
	return nil
}

func (d *Daemon) snapshotLocked() *session.State {
	cp := *d.state
	cp.Domains = append([]string(nil), d.state.Domains...)
	cp.IPv4 = append([]string(nil), d.state.IPv4...)
	cp.IPv6 = append([]string(nil), d.state.IPv6...)
	return &cp
}

func targetFromState(s *session.State) *blocker.Target {
	return &blocker.Target{Domains: s.Domains, IPv4: s.IPv4, IPv6: s.IPv6}
}
