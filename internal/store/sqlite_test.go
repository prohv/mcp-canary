package store

import (
	"path/filepath"
	"testing"
)

func TestSQLiteStoreRoundTrip(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "results.db")
	st, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer st.Close()

	want := Event{
		Ctx: Ctx{
			RunID: "smoke", Trial: "1", Server: "toy",
			Transport: "stdio", SpecVer: "2026-07-28", Ablation: "B0",
		},
		Sink: "stream", Class: "L-STREAM", CanaryID: "c_smoke_EMAIL_00",
		Transform: "b64", Strength: "verbatim", DecodeChain: "raw>b64",
		Offset: 12, Tenant: "acme", EvidenceRef: "sample.log:1", TS: 1700000000,
	}
	if err := st.Emit(want); err != nil {
		t.Fatalf("Emit failed: %v", err)
	}

	got, err := st.QueryEvents("smoke")
	if err != nil {
		t.Fatalf("QueryEvents failed: %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, want [%+v]", got, want)
	}
}
