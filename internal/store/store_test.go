package store

import (
	"bytes"
	"strings"
	"testing"
)

func TestNDJSONRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	st := NewNDJSONStore(&buf)

	want := []Event{
		{
			Ctx: Ctx{
				RunID: "r1", Trial: "t1", Server: "srv", Transport: "stdio",
				SpecVer: "2026-07-28", Ablation: "B0",
			},
			Sink: "stream", Class: "L-STREAM", CanaryID: "c_r1_EMAIL_00",
			Transform: "b64", Strength: "verbatim", DecodeChain: "raw>b64",
			Offset: 42, Tenant: "acme", EvidenceRef: "stdout:line:1", TS: 1700000000,
		},
		{
			Ctx:  Ctx{RunID: "r1", Trial: "t2", Server: "srv"},
			Sink: "disk", Class: "L-DISK", CanaryID: "c_r1_SSN_01",
			Transform: "raw", Strength: "verbatim", DecodeChain: "raw",
			Offset: 0, Tenant: "beta", EvidenceRef: "/tmp/out.log", TS: 1700000001,
		},
	}

	for _, ev := range want {
		if err := st.Emit(ev); err != nil {
			t.Fatalf("Emit failed: %v", err)
		}
	}

	got, err := ReadNDJSON(&buf)
	if err != nil {
		t.Fatalf("ReadNDJSON failed: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestSchemaHasNoSecretValueColumns(t *testing.T) {
	lower := strings.ToLower(SchemaSQL)
	for _, forbidden := range []string{"secret", "raw_value", "canary_value", "plaintext", "pii_value"} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("schema.sql must not contain column %q", forbidden)
		}
	}
}
