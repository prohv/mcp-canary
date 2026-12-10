package pii

import (
	"errors"
	"hash/fnv"
	"sync"
)

// Meta records provenance for a vaulted secret without exposing the value.
type Meta struct {
	Class        string
	Tenant       string
	SourceServer string
	Principal    string
}

type ref struct {
	off, n int
	Meta   Meta
}

// Vault stores real PII values in a contiguous byte arena that is zeroized on Close.
type Vault struct {
	mu     sync.RWMutex
	arena  []byte
	used   int
	idx    map[string]ref
	rev    map[uint64]string
	closed bool
}

// ErrFull is returned when the vault arena has insufficient remaining capacity.
var ErrFull = errors.New("vault arena full")

// NewVault allocates an arena of capBytes and locks it in memory when supported.
func NewVault(capBytes int) (*Vault, error) {
	a := make([]byte, capBytes)
	mlock(a)
	return &Vault{
		arena: a,
		idx:   map[string]ref{},
		rev:   map[uint64]string{},
	}, nil
}

// Put stores real bytes under ph, reusing any existing placeholder for the same value.
func (v *Vault) Put(real []byte, m Meta, ph string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return "", errors.New("vault closed")
	}
	h := fp(real)
	if p, ok := v.rev[h]; ok {
		return p, nil
	}
	if v.used+len(real) > len(v.arena) {
		return "", ErrFull
	}
	copy(v.arena[v.used:], real)
	v.idx[ph] = ref{off: v.used, n: len(real), Meta: m}
	v.rev[h] = ph
	v.used += len(real)
	return ph, nil
}

// Lookup returns the arena slice and metadata for ph. Callers must not retain the slice.
func (v *Vault) Lookup(ph string) ([]byte, Meta, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	r, ok := v.idx[ph]
	if !ok {
		return nil, Meta{}, false
	}
	return v.arena[r.off : r.off+r.n], r.Meta, true
}

// Placeholders returns all active placeholder strings in the vault.
func (v *Vault) Placeholders() []string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	out := make([]string, 0, len(v.idx))
	for p := range v.idx {
		out = append(out, p)
	}
	return out
}

// Close zeroizes the arena, unlocks memory, and invalidates all lookups.
func (v *Vault) Close() {
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.arena {
		v.arena[i] = 0
	}
	munlock(v.arena)
	v.idx, v.rev, v.closed = nil, nil, true
}

func fp(b []byte) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(b)
	return h.Sum64()
}
