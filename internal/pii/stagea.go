package pii

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/hv/mcp-canary/internal/canon"
)

// Span marks a detected PII/secret slice in a canonicalized text view.
type Span struct {
	Start  int
	End    int
	Class  string
	Reason string
	Conf   float64
	Value  string
}

var patterns = []struct {
	class string
	re    *regexp.Regexp
	check func(string) bool
}{
	{"AWS_KEY", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`), nil},
	{"EMAIL", regexp.MustCompile(`\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}\b`), nil},
	{"CARD", regexp.MustCompile(`\b(?:\d[ \-]?){13,19}\b`), luhnOK},
	{"IBAN", regexp.MustCompile(`\b[A-Z]{2}\d{2}[A-Z0-9]{10,30}\b`), mod97OK},
	{"SSN", regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`), ssnPlausible},
	{"PHONE", regexp.MustCompile(`\+\d{1,3}[- ]?\d{2,4}[- ]?\d{3,4}[- ]?\d{3,4}\b`), nil},
}

// StageA is a fast regex + checksum detector over canonicalized views.
type StageA struct{}

// Detect scans all canonicalized views of text and returns deduplicated spans.
func (StageA) Detect(text []byte) []Span {
	var out []Span
	for _, v := range canon.Expand(text, canon.Default()) {
		for _, p := range patterns {
			for _, m := range p.re.FindAllIndex(v.Data, -1) {
				s := string(v.Data[m[0]:m[1]])
				if p.check != nil && !p.check(s) {
					continue
				}
				out = append(out, Span{
					Start:  m[0],
					End:    m[1],
					Class:  p.class,
					Reason: "A:" + p.class + ":" + v.Chain,
					Conf:   0.99,
					Value:  s,
				})
			}
		}
	}
	return dedupSpans(out)
}

func dedupSpans(in []Span) []Span {
	if len(in) <= 1 {
		return in
	}
	sort.Slice(in, func(i, j int) bool {
		if in[i].Class != in[j].Class {
			return in[i].Class < in[j].Class
		}
		if in[i].Value != in[j].Value {
			return in[i].Value < in[j].Value
		}
		return in[i].Start < in[j].Start
	})
	var out []Span
	seen := map[string]bool{}
	for _, sp := range in {
		key := sp.Class + "|" + sp.Value
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, sp)
	}
	return out
}

func luhnOK(raw string) bool {
	var digits []int
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			digits = append(digits, int(r-'0'))
		}
	}
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}
	sum, alt := 0, false
	for i := len(digits) - 1; i >= 0; i-- {
		d := digits[i]
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func mod97OK(iban string) bool {
	if len(iban) < 15 || len(iban) > 34 {
		return false
	}
	rearranged := iban[4:] + iban[:4]
	var n strings.Builder
	for _, ch := range rearranged {
		if ch >= 'A' && ch <= 'Z' {
			fmt.Fprintf(&n, "%d", ch-'A'+10)
		} else if ch >= '0' && ch <= '9' {
			n.WriteRune(ch)
		} else {
			return false
		}
	}
	rem := 0
	for _, ch := range n.String() {
		rem = (rem*10 + int(ch-'0')) % 97
	}
	return rem == 1
}

func ssnPlausible(s string) bool {
	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return false
	}
	return parts[0] != "000" && parts[1] != "00" && parts[2] != "0000"
}
