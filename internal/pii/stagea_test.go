package pii

import (
	"encoding/base64"
	"testing"

	"github.com/hv/mcp-canary/internal/canary"
)

func TestStageADetectsCanariesAndSurrogatesValid(t *testing.T) {
	var seed [32]byte
	seed[0] = 9
	classes := []canary.Class{
		canary.Email, canary.AWSKey, canary.Card, canary.Phone, canary.SSN, canary.IBAN,
	}
	cs := canary.Mint(seed, "stagea", classes, []string{"acme"}, 1)

	var det StageA
	for _, c := range cs {
		// Check raw detection
		spans := det.Detect(c.Value)
		if len(spans) == 0 {
			t.Errorf("StageA failed to detect raw %s (%s)", c.Class, c.Value)
			continue
		}
		if spans[0].Class != c.Class {
			t.Errorf("got class %q, want %q", spans[0].Class, c.Class)
		}

		// Check base64-encoded detection via shared canon
		b64 := base64.StdEncoding.EncodeToString([]byte("val=" + string(c.Value)))
		if encSpans := det.Detect([]byte("payload=" + b64)); len(encSpans) == 0 {
			t.Errorf("StageA failed to detect b64 %s", c.Class)
		}

		// Check surrogate format validity
		surr := Surrogate(c.Class, c.Value)
		if surr == string(c.Value) {
			t.Errorf("surrogate equals real value for %s", c.Class)
		}
		if c.Class == "CARD" && !luhnOK(surr) {
			t.Errorf("card surrogate failed Luhn: %s", surr)
		}
		if c.Class == "IBAN" && !mod97OK(surr) {
			t.Errorf("iban surrogate failed mod97: %s", surr)
		}
	}
}
