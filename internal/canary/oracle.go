package canary

import (
	"bytes"

	"github.com/cloudflare/ahocorasick"
	"github.com/hv/mcp-canary/internal/canon"
	"github.com/hv/mcp-canary/internal/store"
)

// Oracle scans canonicalized views of payloads against minted canary needles.
type Oracle struct {
	m        *ahocorasick.Matcher
	ns       []Needle
	suppress map[string]bool
	meta     map[string]Canary
}

// New builds an Aho-Corasick Oracle over all needles of cs, excluding ambient patterns.
func New(cs []Canary, ambient []string) *Oracle {
	ns := Needles(cs)
	pats := make([]string, len(ns))
	for i, n := range ns {
		pats[i] = string(n.Pat)
	}
	o := &Oracle{
		m:        ahocorasick.NewStringMatcher(pats),
		ns:       ns,
		suppress: map[string]bool{},
		meta:     map[string]Canary{},
	}
	for _, a := range ambient {
		o.suppress[a] = true
	}
	for _, c := range cs {
		o.meta[c.ID] = c
	}
	return o
}

// Scan is the single place where a leak verdict is produced.
func (o *Oracle) Scan(sink, ref string, payload []byte, ctx store.Ctx) []store.Event {
	var evs []store.Event
	seen := map[string]bool{}
	for _, v := range canon.Expand(payload, canon.Default()) {
		for _, idx := range o.m.MatchThreadSafe(v.Data) {
			n := o.ns[idx]
			c := o.meta[n.CanaryID]
			key := n.CanaryID + "|" + sink + "|" + n.Transform + "|" + ref
			if seen[key] || o.suppress[string(n.Pat)] {
				continue
			}
			seen[key] = true
			evs = append(evs, store.Event{
				Ctx:         ctx,
				Sink:        sink,
				Class:       classOf(sink),
				CanaryID:    n.CanaryID,
				Transform:   n.Transform,
				Strength:    n.Strength.String(),
				DecodeChain: v.Chain,
				Offset:      int64(bytes.Index(v.Data, n.Pat)),
				Tenant:      c.Tenant,
				EvidenceRef: ref,
			})
		}
	}
	return evs
}

func classOf(sink string) string {
	return map[string]string{
		"disk":    "L-DISK",
		"stream":  "L-STREAM",
		"net":     "L-EGRESS-NET",
		"header":  "L-HDR-MIRROR",
		"context": "L-CTX-BLOAT",
	}[sink]
}
