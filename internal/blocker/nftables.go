package blocker

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// NFTables blocks domains at the firewall: an `inet selfcontrol` table with
// IPv4/IPv6 sets and an output-hook chain that rejects traffic to them.
type NFTables struct {
	NftPath string
	Table   string
}

func NewNFTables() *NFTables {
	return &NFTables{NftPath: "/sbin/nft", Table: "selfcontrol"}
}

func (n *NFTables) Name() string { return "nftables" }

func (n *NFTables) nft() string {
	if n.NftPath == "" {
		return "/sbin/nft"
	}
	return n.NftPath
}

func (n *NFTables) table() string {
	if n.Table == "" {
		return "selfcontrol"
	}
	return n.Table
}

// Apply uses the already-resolved addresses from Target. It must NOT resolve
// here: on a re-apply mid-session hosts has poisoned DNS, so the set would empty.
func (n *NFTables) Apply(ctx context.Context, t *Target) error {
	return n.run(ctx, n.script(t.IPv4, t.IPv6))
}

func (n *NFTables) Verify(ctx context.Context, t *Target) error {
	out, err := n.list(ctx)
	if err != nil {
		return fmt.Errorf("nftables: table %q missing: %w", n.table(), err)
	}
	if !strings.Contains(out, "@blocked4") || !strings.Contains(out, "@blocked6") {
		return fmt.Errorf("nftables: reject rules missing in table %q", n.table())
	}
	return nil
}

func (n *NFTables) Remove(ctx context.Context, t *Target) error {
	// `add` before `delete` so delete doesn't fail when the table is gone.
	script := fmt.Sprintf("add table inet %s\ndelete table inet %s\n", n.table(), n.table())
	return n.run(ctx, script)
}

func (n *NFTables) script(v4, v6 []string) string {
	t := n.table()
	var b strings.Builder
	fmt.Fprintf(&b, "add table inet %s\n", t)
	fmt.Fprintf(&b, "delete table inet %s\n", t)
	fmt.Fprintf(&b, "add table inet %s\n", t)
	fmt.Fprintf(&b, "add set inet %s blocked4 { type ipv4_addr; }\n", t)
	fmt.Fprintf(&b, "add set inet %s blocked6 { type ipv6_addr; }\n", t)
	fmt.Fprintf(&b, "add chain inet %s output { type filter hook output priority 0; policy accept; }\n", t)
	fmt.Fprintf(&b, "add rule inet %s output ip daddr @blocked4 reject\n", t)
	fmt.Fprintf(&b, "add rule inet %s output ip6 daddr @blocked6 reject\n", t)
	if len(v4) > 0 {
		fmt.Fprintf(&b, "add element inet %s blocked4 { %s }\n", t, strings.Join(v4, ", "))
	}
	if len(v6) > 0 {
		fmt.Fprintf(&b, "add element inet %s blocked6 { %s }\n", t, strings.Join(v6, ", "))
	}
	return b.String()
}

func (n *NFTables) run(ctx context.Context, script string) error {
	cmd := exec.CommandContext(ctx, n.nft(), "-f", "-")
	cmd.Stdin = strings.NewReader(script)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nftables: %s -f -: %w: %s", n.nft(), err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (n *NFTables) list(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, n.nft(), "list", "table", "inet", n.table())
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
