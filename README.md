# Self-Control (Debian)

A local [SelfControl](https://selfcontrolapp.com/) for Debian. Blocks distracting
domains for a set time, with **no off switch**: while a session is active the
block can't be lifted. Personal tool, Debian + systemd only.

## Architecture

Two binaries:

| Binary         | Privilege | Role |
|----------------|-----------|------|
| `selfcontrold` | root      | enforcer: applies and guards the block |
| `selfcontrol`  | user      | TUI client: start / status / extend |

The client has no power — it only sends commands to the daemon over the unix
socket `/run/selfcontrol.sock`. The daemon owns enforcement.

## Enforcement

- **systemd** (`Restart=always`) — a `kill` doesn't lift the block.
- **`/etc/hosts` + immutable flag** (`FS_IMMUTABLE_FL`, like `chattr +i`).
- **nftables** — firewall-level block by IP (see Limitations).
- **Watchdog** — re-applies records if tampered with.
- **State** in `/var/lib/selfcontrol/state.json` (0600, root); re-applied on boot.

### Time model

State stores `{start, duration, elapsed, last_checkpoint, boot_id}`, not an end
time. `elapsed` only advances on the monotonic clock, so `date -s` can't shorten a
session; downtime pauses the timer instead of advancing it.

## Limitations

Friction against your future self, not a fortress — root can always override.

- `/etc/hosts` alone is bypassed by browser **DNS-over-HTTPS**; nftables is required.
- Even together it's best-effort: CDNs, IP churn, public DoH resolvers.
- Exact-name match. Each domain is auto-expanded to `www.` and apex
  (`twitch.tv` ↔ `www.twitch.tv`); deeper subdomains need a DNS-level block.

## Config

Read only by the client. Priority: `~/.config/selfcontrol/config.yaml` →
`/etc/selfcontrol/config.yaml` (system template) → built-in default. Edits from the
TUI save to the user path. See `configs/blocklists/example.yaml`.

## Build & install

```sh
make build            # bin/selfcontrol, bin/selfcontrold
sudo make install     # binaries + systemd unit, enables the daemon
selfcontrol           # run the TUI
```

## Usage

In the TUI: `s` start (toggle blocklists with space, `All` row selects all,
`e` opens the editor), `e` extend an active session, `q` quit. The countdown shows
while a session is active.

## Layout

```
cmd/selfcontrol/   TUI client          cmd/selfcontrold/  root daemon
internal/tui/      Bubble Tea UI       internal/daemon/   loop, watchdog, socket
internal/blocker/  hosts, nftables     internal/session/  state + time model
internal/ipc/      client↔daemon       internal/config/   blocklists (YAML)
```
