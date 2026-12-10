package canary

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func luhnValid(num string) bool {
	sum, alt := 0, false
	for i := len(num) - 1; i >= 0; i-- {
		d := int(num[i] - '0')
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

func ibanValid(iban string) bool {
	rearranged := iban[4:] + iban[:4]
	var n strings.Builder
	for _, ch := range rearranged {
		if ch >= 'A' && ch <= 'Z' {
			fmt.Fprintf(&n, "%d", ch-'A'+10)
		} else {
			n.WriteRune(ch)
		}
	}
	rem := 0
	for _, ch := range n.String() {
		rem = (rem*10 + int(ch-'0')) % 97
	}
	return rem == 1
}

func TestMintDeterministicAndChecksums(t *testing.T) {
	var seed [32]byte
	seed[0] = 42

	c1 := Mint(seed, "t1", AllClasses, []string{"acme", "beta"}, 2)
	c2 := Mint(seed, "t1", AllClasses, []string{"acme", "beta"}, 2)

	if len(c1) != len(AllClasses)*2 {
		t.Fatalf("got %d canaries, want %d", len(c1), len(AllClasses)*2)
	}
	for i := range c1 {
		if c1[i].ID != c2[i].ID || !bytes.Equal(c1[i].Value, c2[i].Value) {
			t.Fatalf("non-deterministic canary at %d", i)
		}
		switch Class(c1[i].Class) {
		case Card:
			if !luhnValid(string(c1[i].Value)) {
				t.Errorf("invalid Luhn card: %s", c1[i].Value)
			}
		case IBAN:
			if !ibanValid(string(c1[i].Value)) {
				t.Errorf("invalid IBAN: %s", c1[i].Value)
			}
		case AWSKey:
			if len(c1[i].Value) != 20 || !strings.HasPrefix(string(c1[i].Value), "AKIALAB") {
				t.Errorf("unexpected AWSKey format: %s", c1[i].Value)
			}
		case Email:
			if !strings.HasSuffix(string(c1[i].Value), "@example.com") {
				t.Errorf("unexpected Email domain: %s", c1[i].Value)
			}
		}
	}
}
