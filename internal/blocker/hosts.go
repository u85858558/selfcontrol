package blocker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const HostsPath = "/etc/hosts"

// Everything between these markers is ours and rewritten wholesale.
const (
	beginMarker = "# >>> selfcontrol begin >>>"
	endMarker   = "# <<< selfcontrol end <<<"
)

// Hosts blocks domains via /etc/hosts, then sets FS_IMMUTABLE_FL (`chattr +i`)
// so only the daemon can edit it.
type Hosts struct {
	Path string
}

func NewHosts() *Hosts { return &Hosts{Path: HostsPath} }

func (h *Hosts) Name() string { return "hosts" }

func (h *Hosts) path() string {
	if h.Path == "" {
		return HostsPath
	}
	return h.Path
}

func (h *Hosts) Apply(ctx context.Context, t *Target) error {
	data, err := os.ReadFile(h.path())
	if err != nil {
		return fmt.Errorf("hosts: reading %s: %w", h.path(), err)
	}

	body := stripBlock(string(data))
	body = strings.TrimRight(body, "\n")
	if body != "" {
		body += "\n"
	}
	body += renderBlock(t.Domains)

	// Clear immutable so rename can replace the file; ignore the error (some
	// filesystems lack the flag, blocking just degrades).
	_ = SetImmutable(h.path(), false)
	if err := h.write(body); err != nil {
		return err
	}
	_ = SetImmutable(h.path(), true)
	return nil
}

func (h *Hosts) Verify(ctx context.Context, t *Target) error {
	data, err := os.ReadFile(h.path())
	if err != nil {
		return fmt.Errorf("hosts: reading %s: %w", h.path(), err)
	}
	block, ok := extractBlock(string(data))
	if !ok {
		return fmt.Errorf("hosts: selfcontrol block missing or corrupted")
	}
	for _, d := range t.Domains {
		d = normalizeDomain(d)
		if d == "" {
			continue
		}
		if !strings.Contains(block, "0.0.0.0 "+d+"\n") {
			return fmt.Errorf("hosts: domain %q not blocked", d)
		}
	}
	return nil
}

func (h *Hosts) Remove(ctx context.Context, t *Target) error {
	data, err := os.ReadFile(h.path())
	if err != nil {
		return fmt.Errorf("hosts: reading %s: %w", h.path(), err)
	}
	body := strings.TrimRight(stripBlock(string(data)), "\n") + "\n"

	_ = SetImmutable(h.path(), false)
	return h.write(body)
}

func (h *Hosts) write(content string) error {
	dir := filepath.Dir(h.path())
	tmp, err := os.CreateTemp(dir, ".selfcontrol-hosts-*")
	if err != nil {
		return fmt.Errorf("hosts: creating temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, h.path()); err != nil {
		return fmt.Errorf("hosts: replacing %s: %w", h.path(), err)
	}
	return nil
}

func renderBlock(domains []string) string {
	var b strings.Builder
	b.WriteString(beginMarker + "\n")
	b.WriteString("# managed by selfcontrol — do not edit by hand\n")
	seen := map[string]bool{}
	for _, d := range domains {
		d = normalizeDomain(d)
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		fmt.Fprintf(&b, "0.0.0.0 %s\n", d)
		fmt.Fprintf(&b, ":: %s\n", d)
	}
	b.WriteString(endMarker + "\n")
	return b.String()
}

func stripBlock(content string) string {
	start := strings.Index(content, beginMarker)
	if start == -1 {
		return content
	}
	before := content[:start]
	end := strings.Index(content, endMarker)
	if end == -1 {
		return before
	}
	after := content[end+len(endMarker):]
	after = strings.TrimPrefix(after, "\n")
	return before + after
}

func extractBlock(content string) (string, bool) {
	start := strings.Index(content, beginMarker)
	end := strings.Index(content, endMarker)
	if start == -1 || end == -1 || end < start {
		return "", false
	}
	return content[start : end+len(endMarker)], true
}

func normalizeDomain(d string) string {
	return strings.ToLower(strings.TrimSpace(d))
}
