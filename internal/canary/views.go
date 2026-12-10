package canary

import (
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// Strength classifies the false-positive resistance of a matched needle.
type Strength uint8

const (
	Verbatim Strength = iota
	Derived
	Weak
)

func (s Strength) String() string {
	return []string{"verbatim", "derived", "weak"}[s]
}

// Needle is a single encoded pattern derived from a Canary.
type Needle struct {
	CanaryID  string
	Transform string
	Strength  Strength
	Pat       []byte
}

const minVerbatim = 12 // kills short-pattern false positives

// Needles generates all transform variants for the given canaries.
func Needles(cs []Canary) []Needle {
	var ns []Needle
	add := func(c Canary, tf string, s Strength, p []byte) {
		if s == Verbatim && len(p) < minVerbatim {
			return
		}
		ns = append(ns, Needle{CanaryID: c.ID, Transform: tf, Strength: s, Pat: p})
	}
	for _, c := range cs {
		v := c.Value
		add(c, "raw", Verbatim, v)
		add(c, "fold", Verbatim, bytes.ToLower(v))
		add(c, "url", Verbatim, []byte(url.QueryEscape(string(v))))
		add(c, "b64", Verbatim, []byte(base64.StdEncoding.EncodeToString(v)))
		add(c, "hex", Verbatim, []byte(hex.EncodeToString(v)))
		j, _ := json.Marshal(string(v))
		add(c, "json", Verbatim, bytes.Trim(j, `"`))
		add(c, "deflate", Verbatim, deflate(v))
		add(c, "zw", Verbatim, injectZW(v))
		add(c, "core8", Weak, []byte(c.Core[:8]))
		s256, m5 := sha256.Sum256(v), md5.Sum(v)
		add(c, "sha256", Derived, []byte(fmt.Sprintf("%x", s256)))
		add(c, "md5", Derived, []byte(fmt.Sprintf("%x", m5)))
	}
	return ns
}

func deflate(v []byte) []byte {
	var b bytes.Buffer
	w, _ := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	_, _ = w.Write(v)
	_ = w.Close()
	return b.Bytes()
}

func injectZW(v []byte) []byte {
	var b strings.Builder
	for i, r := range string(v) {
		b.WriteRune(r)
		if i%3 == 2 {
			b.WriteRune('\u200B')
		}
	}
	return []byte(b.String())
}
