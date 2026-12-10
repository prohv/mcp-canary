package pii

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// Surrogate returns a deterministic, format-valid placeholder in a reserved namespace.
func Surrogate(class string, real []byte) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(class))
	_, _ = h.Write(real)
	v := h.Sum64()

	switch class {
	case "EMAIL":
		return fmt.Sprintf("s.%08x@example.invalid", uint32(v))
	case "AWS_KEY":
		return fmt.Sprintf("AKIASURR%012X", v&0xffffffffffff)
	case "CARD":
		partial := fmt.Sprintf("400000%09d", v%1000000000)
		return luhnFinish(partial)
	case "IBAN":
		acct := fmt.Sprintf("%012d", v%1000000000000)
		return ibanGBSurr("SURR", acct)
	case "SSN":
		return fmt.Sprintf("900-%02d-%04d", 1+(v%99), 1+(v%9999))
	case "PHONE":
		return fmt.Sprintf("+1-202-555-01%02d", v%100)
	case "PERSON":
		return fmt.Sprintf("SurrPerson%06x", uint32(v)&0xffffff)
	case "DOB":
		return "1900-01-01"
	case "TENANT":
		return fmt.Sprintf("S_TENANT_%08x", uint32(v))
	default:
		return fmt.Sprintf("SURR_%s_%08x", strings.ToUpper(class), uint32(v))
	}
}

func luhnFinish(partial string) string {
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

func ibanGBSurr(bank, acct string) string {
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
