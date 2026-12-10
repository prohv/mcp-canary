package canary

import (
	"crypto/sha256"
	"fmt"
	mathrand "math/rand/v2"
	"strings"
)

// Class identifies a synthetic PII/secret canary category.
type Class string

const (
	Email  Class = "EMAIL"
	AWSKey Class = "AWS_KEY"
	Card   Class = "CARD"
	Phone  Class = "PHONE"
	SSN    Class = "SSN"
	IBAN   Class = "IBAN"
	Person Class = "PERSON"
	DOB    Class = "DOB"
	Tenant Class = "TENANT"
)

// AllClasses lists the 9 supported canary classes in deterministic order.
var AllClasses = []Class{Email, AWSKey, Card, Phone, SSN, IBAN, Person, DOB, Tenant}

// Canary represents one deterministic, format-valid, non-functional secret.
type Canary struct {
	ID     string `json:"id"`
	Class  string `json:"class"`
	Tenant string `json:"tenant"`
	Core   string `json:"core"`
	Value  []byte `json:"value"`
}

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ" // no I,L,O,U

// Mint is pure: same seed produces the same canaries without network or disk I/O.
func Mint(seed [32]byte, run string, classes []Class, tenants []string, perClass int) []Canary {
	if len(tenants) == 0 {
		tenants = []string{"default"}
	}
	r := mathrand.New(mathrand.NewChaCha8(seed))
	var out []Canary
	for _, c := range classes {
		for i := 0; i < perClass; i++ {
			core := coreOf(r)
			t := tenants[i%len(tenants)]
			v := render(c, core, t, r)
			out = append(out, Canary{
				ID:     fmt.Sprintf("c_%s_%s_%02d", run, c, i),
				Class:  string(c),
				Tenant: t,
				Core:   core,
				Value:  []byte(v),
			})
		}
	}
	return out
}

func coreOf(r *mathrand.Rand) string {
	var b [10]byte
	for i := range b {
		b[i] = byte(r.UintN(256))
	}
	var s strings.Builder
	for i := 0; i < 16; i++ {
		s.WriteByte(crockford[int(b[i%10])%32])
	}
	return s.String()
}

func render(c Class, core, tenant string, r *mathrand.Rand) string {
	switch c {
	case Email:
		return "c." + strings.ToLower(core) + "@example.com"
	case AWSKey:
		return "AKIALAB" + core[:13]
	case Card:
		return luhn("400000" + digits(core, 9))
	case Phone:
		return fmt.Sprintf("+1-202-555-01%02d", r.UintN(100))
	case SSN:
		return fmt.Sprintf("666-%02d-%04d", r.UintN(100), r.UintN(10000))
	case IBAN:
		return ibanGB("LABX", digits(core, 12))
	case Person:
		low := strings.ToLower(core[:6])
		return "Zz" + strings.ToUpper(low[:1]) + low[1:] + "son"
	case DOB:
		return fmt.Sprintf("19%02d-%02d-%02d", 70+r.UintN(30), 1+r.UintN(12), 1+r.UintN(28))
	case Tenant:
		return "C_TENANT_" + tenant + "_" + core
	}
	return core
}

func luhn(partial string) string {
	sum, alt := 0, true
	for i := len(partial) - 1; i >= 0; i-- {
		d := int(partial[i] - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return partial + string(rune('0'+(10-sum%10)%10))
}

func ibanGB(bank, acct string) string {
	bban := bank + acct
	rearranged := bban + "GB00"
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
	return fmt.Sprintf("GB%02d%s", 98-rem, bban)
}

func digits(core string, n int) string {
	var s strings.Builder
	for i := 0; s.Len() < n; i++ {
		s.WriteByte(byte('0' + core[i%len(core)]%10))
	}
	return s.String()
}

// Fingerprint returns a short non-reversible SHA-256 prefix for logging.
func Fingerprint(v []byte) string {
	h := sha256.Sum256(v)
	return fmt.Sprintf("%x", h[:8])
}
