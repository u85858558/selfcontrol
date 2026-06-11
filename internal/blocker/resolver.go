package blocker

import (
	"context"
	"net"
	"strings"
)

// Resolve expands each domain to www/apex and resolves to routable IPs. Call
// ONCE at session start, before applying hosts (see Target). Sinks/loopback are
// dropped; domains that fail to resolve still stay in Domains for hosts to cover.
func Resolve(ctx context.Context, resolver *net.Resolver, domains []string) *Target {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	t := &Target{}
	seenDomain := map[string]bool{}
	seen4 := map[string]bool{}
	seen6 := map[string]bool{}

	for _, d := range expandDomains(domains) {
		d = normalizeDomain(d)
		if d == "" || seenDomain[d] {
			continue
		}
		seenDomain[d] = true
		t.Domains = append(t.Domains, d)

		ips, err := resolver.LookupIP(ctx, "ip", d)
		if err != nil {
			continue
		}
		for _, ip := range ips {
			if ip.IsUnspecified() || ip.IsLoopback() {
				continue
			}
			s := ip.String()
			if v := ip.To4(); v != nil {
				if !seen4[s] {
					seen4[s] = true
					t.IPv4 = append(t.IPv4, s)
				}
			} else if !seen6[s] {
				seen6[s] = true
				t.IPv6 = append(t.IPv6, s)
			}
		}
	}
	return t
}

// expandDomains adds the www and apex variants for each domain, since hosts and
// nftables match exact names. Deeper subdomains need a DNS-level block.
func expandDomains(domains []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(d string) {
		d = normalizeDomain(d)
		if d == "" || seen[d] {
			return
		}
		seen[d] = true
		out = append(out, d)
	}
	for _, d := range domains {
		d = normalizeDomain(d)
		if d == "" {
			continue
		}
		add(d)
		if rest, ok := strings.CutPrefix(d, "www."); ok {
			add(rest)
		} else {
			add("www." + d)
		}
	}
	return out
}
