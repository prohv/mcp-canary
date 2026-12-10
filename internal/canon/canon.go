package canon

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"io"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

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

var (
	reB64 = regexp.MustCompile(`[A-Za-z0-9+/_\-]{16,}={0,2}`)
	reHex = regexp.MustCompile(`(?:[0-9a-fA-F]{2}){16,}`)
	reEsc = regexp.MustCompile(`\\u([0-9a-fA-F]{4})`)
	zw    = map[rune]bool{
		'\u200B': true,
		'\u200C': true,
		'\u200D': true,
		'\uFEFF': true,
		'\u00AD': true,
		'\u2060': true,
	}
)

type dec struct {
	kind string
	fn   func([]byte, Opt) ([]byte, bool)
}

var decoders = []dec{
	{"url", dURL},
	{"b64", dB64},
	{"hex", dHex},
	{"json", dJSON},
	{"inflate", dInflate},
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

func dURL(b []byte, _ Opt) ([]byte, bool) {
	if !bytes.ContainsRune(b, '%') {
		return nil, false
	}
	s, err := url.PathUnescape(string(b))
	return []byte(s), err == nil && s != string(b)
}

// dB64 decodes embedded base64 runs in-place so surrounding log lines still parse.
func dB64(b []byte, _ Opt) ([]byte, bool) {
	changed := false
	res := reB64.ReplaceAllFunc(b, func(m []byte) []byte {
		for _, enc := range []*base64.Encoding{
			base64.StdEncoding,
			base64.RawStdEncoding,
			base64.URLEncoding,
			base64.RawURLEncoding,
		} {
			if v, err := enc.DecodeString(string(m)); err == nil && (printable(v) || isCompressed(v)) {
				changed = true
				return v
			}
		}
		return m
	})
	return res, changed
}

func dHex(b []byte, _ Opt) ([]byte, bool) {
	changed := false
	res := reHex.ReplaceAllFunc(b, func(m []byte) []byte {
		if v, err := hex.DecodeString(string(m)); err == nil && printable(v) {
			changed = true
			return v
		}
		return m
	})
	return res, changed
}

func dJSON(b []byte, _ Opt) ([]byte, bool) {
	if !bytes.Contains(b, []byte(`\u`)) && !bytes.Contains(b, []byte(`\/`)) &&
		!bytes.Contains(b, []byte(`\n`)) && !bytes.Contains(b, []byte(`\t`)) &&
		!bytes.Contains(b, []byte(`\"`)) {
		return nil, false
	}
	s := reEsc.ReplaceAllStringFunc(string(b), func(m string) string {
		var r rune
		_, _ = fmt.Sscanf(m[2:], "%x", &r)
		return string(r)
	})
	s = strings.NewReplacer(`\/`, `/`, `\n`, "\n", `\t`, "\t", `\"`, `"`).Replace(s)
	return []byte(s), s != string(b)
}

func dInflate(b []byte, o Opt) ([]byte, bool) {
	var r io.ReadCloser
	var err error
	switch {
	case len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b:
		r, err = gzip.NewReader(bytes.NewReader(b))
	case len(b) > 2 && b[0] == 0x78:
		r, err = zlib.NewReader(bytes.NewReader(b))
	default:
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	defer r.Close()
	v, err := io.ReadAll(io.LimitReader(r, int64(o.MaxInflate)))
	return v, err == nil && len(v) > 0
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

func isCompressed(b []byte) bool {
	return len(b) > 2 && ((b[0] == 0x1f && b[1] == 0x8b) || b[0] == 0x78)
}

func printable(b []byte) bool {
	if !utf8.Valid(b) {
		return false
	}
	n := 0
	for _, r := range string(b) {
		if unicode.IsPrint(r) || unicode.IsSpace(r) {
			n++
		}
	}
	return n*10 >= len([]rune(string(b)))*9
}

func hash(b []byte) uint64 {
	h := fnv.New64a()
	h.Write(b)
	return h.Sum64()
}
