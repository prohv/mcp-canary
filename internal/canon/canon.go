package canon

import (
	"bytes"
	"hash/fnv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// View represents one canonicalized representation of an input payload.
type View struct {
	Chain string
	Data  []byte
}

// Opt bounds the transitive expansion of decoders.
type Opt struct {
	MaxDepth   int
	MaxViews   int
	MaxBytes   int
	MaxInflate int
}

// Default returns the standard bounded canonicalization options.
func Default() Opt {
	return Opt{MaxDepth: 3, MaxViews: 48, MaxBytes: 1 << 20, MaxInflate: 4 << 20}
}

var zw = map[rune]bool{
	'\u200B': true,
	'\u200C': true,
	'\u200D': true,
	'\uFEFF': true,
	'\u00AD': true,
	'\u2060': true,
}

type dec struct {
	kind string
	fn   func([]byte, Opt) ([]byte, bool)
}

var decoders = []dec{
	{"zw", dZW},
	{"ws", dWS},
	{"fold", dFold},
	{"nfkc", dNFKC},
}

// Expand returns raw + transitively decoded views. Bounded, dedup'd, deterministic.
func Expand(b []byte, o Opt) []View {
	out := []View{{Chain: "raw", Data: b}}
	seen := map[uint64]bool{hash(b): true}
	for i := 0; i < len(out); i++ {
		if strings.Count(out[i].Chain, ">") >= o.MaxDepth {
			continue
		}
		for _, d := range decoders {
			nb, ok := d.fn(out[i].Data, o)
			if !ok || len(nb) == 0 || len(nb) > o.MaxBytes {
				continue
			}
			h := hash(nb)
			if seen[h] {
				continue
			}
			seen[h] = true
			out = append(out, View{Chain: out[i].Chain + ">" + d.kind, Data: nb})
			if len(out) >= o.MaxViews {
				return out
			}
		}
	}
	return out
}

func dZW(b []byte, _ Opt) ([]byte, bool) {
	s := string(b)
	out := strings.Map(func(r rune) rune {
		if zw[r] {
			return -1
		}
		return r
	}, s)
	return []byte(out), out != s
}

func dWS(b []byte, _ Opt) ([]byte, bool) {
	s := string(b)
	out := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	return []byte(out), out != s
}

func dFold(b []byte, _ Opt) ([]byte, bool) {
	v := bytes.ToLower(b)
	return v, !bytes.Equal(v, b)
}

func dNFKC(b []byte, _ Opt) ([]byte, bool) {
	v := norm.NFKC.Bytes(b)
	return v, !bytes.Equal(v, b)
}

func hash(b []byte) uint64 {
	h := fnv.New64a()
	h.Write(b)
	return h.Sum64()
}
