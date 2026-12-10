package canary

import "testing"

func TestNeedlesTransformsAndStrength(t *testing.T) {
	var seed [32]byte
	seed[0] = 1
	cs := Mint(seed, "smoke", []Class{Email}, []string{"acme"}, 1)
	ns := Needles(cs)

	wantTransforms := map[string]Strength{
		"raw":     Verbatim,
		"fold":    Verbatim,
		"url":     Verbatim,
		"b64":     Verbatim,
		"hex":     Verbatim,
		"json":    Verbatim,
		"deflate": Verbatim,
		"zw":      Verbatim,
		"core8":   Weak,
		"sha256":  Derived,
		"md5":     Derived,
	}

	got := map[string]Strength{}
	for _, n := range ns {
		if n.Strength == Verbatim && len(n.Pat) < minVerbatim {
			t.Errorf("verbatim needle %s too short: %d", n.Transform, len(n.Pat))
		}
		got[n.Transform] = n.Strength
	}
	for tf, wantS := range wantTransforms {
		s, ok := got[tf]
		if !ok {
			t.Errorf("missing transform %q", tf)
			continue
		}
		if s != wantS {
			t.Errorf("transform %q strength = %s, want %s", tf, s, wantS)
		}
	}
}
