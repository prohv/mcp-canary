package canon

import (
	"bytes"
	"testing"
)

func hasView(views []View, want string) (string, bool) {
	for _, v := range views {
		if bytes.Contains(v.Data, []byte(want)) {
			return v.Chain, true
		}
	}
	return "", false
}

func TestExpandTextNormalizers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"zero_width", "c.ab\u200Bcd@exa\u200Dmple.com", "c.abcd@example.com"},
		{"whitespace", "AKIA\tLAB1 234\n5678", "AKIALAB12345678"},
		{"case_fold", "C.ABCD@EXAMPLE.COM", "c.abcd@example.com"},
		{"nfkc_fullwidth", "ｃ．ａｂｃｄ＠ｅｘａｍｐｌｅ．ｃｏｍ", "c.abcd@example.com"},
		{"nfkc_then_zw", "ｃ．ａ\u200Bｂｃｄ", "c.abcd"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			views := Expand([]byte(tc.input), Default())
			if _, ok := hasView(views, tc.want); !ok {
				t.Fatalf("Expand(%q) did not produce %q; views=%v", tc.input, tc.want, views)
			}
		})
	}
}
