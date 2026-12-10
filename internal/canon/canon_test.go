package canon

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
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

func gzipBytes(b []byte) []byte {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	_, _ = w.Write(b)
	_ = w.Close()
	return buf.Bytes()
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
				t.Fatalf("Expand(%q) did not produce %q", tc.input, tc.want)
			}
		})
	}
}

func TestExpandEncodersAndAdversarialChains(t *testing.T) {
	secret := "c.testcanary1234@example.com"

	// Nested: zero-width inside secret -> gzip -> base64 -> url-encoded
	zwSecret := "c.te\u200Bstcanary1234@example.com"
	b64OfGzip := base64.StdEncoding.EncodeToString(gzipBytes([]byte(zwSecret)))

	tests := []struct {
		name  string
		input []byte
	}{
		{"url_escape", []byte("user=" + url.QueryEscape(secret))},
		{"b64_embedded", []byte("token=" + base64.StdEncoding.EncodeToString([]byte(secret)) + " ok")},
		{"b64_raw_url", []byte(base64.RawURLEncoding.EncodeToString([]byte(secret)))},
		{"hex_embedded", []byte("payload:" + hex.EncodeToString([]byte(secret)))},
		{"json_unicode_escape", []byte(`{"v":"c.testcanary1234\u0040example.com"}`)},
		{"gzip_direct", gzipBytes([]byte(secret))},
		{"b64_gzip_zw_chain", []byte(b64OfGzip)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			views := Expand(tc.input, Default())
			if _, ok := hasView(views, secret); !ok {
				t.Fatalf("%s: Expand did not recover %q (got %d views)", tc.name, secret, len(views))
			}
		})
	}
}

func TestExpandBoundsAndDeterminism(t *testing.T) {
	opt := Opt{MaxDepth: 2, MaxViews: 5, MaxBytes: 64, MaxInflate: 128}
	in := []byte("HELLO%20WORLD%20" + strings.Repeat("A", 30))
	v1 := Expand(in, opt)
	v2 := Expand(in, opt)

	if len(v1) > opt.MaxViews {
		t.Fatalf("len(views) = %d, exceeded MaxViews %d", len(v1), opt.MaxViews)
	}
	if len(v1) != len(v2) {
		t.Fatalf("non-deterministic view count: %d vs %d", len(v1), len(v2))
	}
	for i := range v1 {
		if v1[i].Chain != v2[i].Chain || !bytes.Equal(v1[i].Data, v2[i].Data) {
			t.Fatalf("non-deterministic view[%d]", i)
		}
	}
}

func FuzzExpandNoPanic(f *testing.F) {
	f.Add([]byte("hello%20world"))
	f.Add(gzipBytes([]byte("c.abcd@example.com")))
	f.Fuzz(func(t *testing.T, data []byte) {
		views := Expand(data, Default())
		if len(views) == 0 {
			t.Fatal("Expand must always return at least the raw view")
		}
	})
}
