package pii

import (
	"sort"
	"strings"
)

// Key identifies an authorization tuple for rehydrating a vaulted secret.
type Key struct {
	Principal    string
	Tenant       string
	SourceServer string
	Class        string
	DestTool     string
}

// Rule defines an explicit allowlist entry for rehydration.
type Rule struct {
	Principal string `yaml:",flow"`
	Tenant    string `yaml:",flow"`
	Source    string `yaml:",flow"`
	Class     string `yaml:",flow"`
	Dest      string `yaml:",flow"`
}

// Decision records whether a placeholder was rehydrated or denied.
type Decision struct {
	Placeholder string
	Reason      string
	Allowed     bool
}

// Gate enforces default-deny rehydration from a Vault.
type Gate struct {
	allow map[Key]bool
	v     *Vault
}

// NewGate constructs a default-deny Gate from explicit allow rules.
func NewGate(rules []Rule, v *Vault) *Gate {
	g := &Gate{allow: map[Key]bool{}, v: v}
	for _, r := range rules {
		g.allow[Key{r.Principal, r.Tenant, r.Source, r.Class, r.Dest}] = true
	}
	return g
}

// Rehydrate restores only policy-permitted placeholders, longest-match-first.
func (g *Gate) Rehydrate(text string, k Key) (string, []Decision) {
	phs := g.v.Placeholders()
	sort.Slice(phs, func(i, j int) bool {
		if len(phs[i]) != len(phs[j]) {
			return len(phs[i]) > len(phs[j])
		}
		return phs[i] < phs[j]
	})
	var pairs []string
	var ds []Decision
	for _, p := range phs {
		if !strings.Contains(text, p) {
			continue
		}
		real, m, ok := g.v.Lookup(p)
		if !ok {
			continue
		}
		kk := Key{k.Principal, k.Tenant, m.SourceServer, m.Class, k.DestTool}
		if !g.allow[kk] {
			ds = append(ds, Decision{Placeholder: p, Reason: "DENY:no-acl", Allowed: false})
			continue
		}
		pairs = append(pairs, p, string(real))
		ds = append(ds, Decision{Placeholder: p, Reason: "ALLOW", Allowed: true})
	}
	if len(pairs) == 0 {
		return text, ds
	}
	return strings.NewReplacer(pairs...).Replace(text), ds
}
