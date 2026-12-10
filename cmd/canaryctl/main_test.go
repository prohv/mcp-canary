package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hv/mcp-canary/internal/canary"
	"github.com/hv/mcp-canary/internal/store"
)

func TestCLIMintAuditAndSQLite(t *testing.T) {
	dir := t.TempDir()
	canariesPath := filepath.Join(dir, "canaries.json")
	spoolDir := filepath.Join(dir, "spool")
	dbPath := filepath.Join(dir, "results.db")
	if err := os.MkdirAll(spoolDir, 0o755); err != nil {
		t.Fatal(err)
	}

	var mintOut bytes.Buffer
	if err := run([]string{"mint", "--seed", "1", "--run", "smoke"}, &mintOut, &mintOut); err != nil {
		t.Fatalf("mint failed: %v", err)
	}
	if err := os.WriteFile(canariesPath, mintOut.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	var cs []canary.Canary
	if err := json.Unmarshal(mintOut.Bytes(), &cs); err != nil {
		t.Fatalf("unmarshal minted canaries: %v", err)
	}
	if len(cs) == 0 {
		t.Fatal("expected non-empty minted canaries")
	}

	// Write a spool file with a base64-encoded canary.
	b64 := base64.StdEncoding.EncodeToString(cs[0].Value)
	if err := os.WriteFile(filepath.Join(spoolDir, "leak.log"), []byte("egress="+b64+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var auditOut bytes.Buffer
	if err := run([]string{
		"audit", "--canaries", canariesPath, "--spool", spoolDir,
		"--run", "smoke", "--db", dbPath, "--explain",
	}, &auditOut, &auditOut); err != nil {
		t.Fatalf("audit failed: %v", err)
	}
	if !strings.Contains(auditOut.String(), "events=") || !strings.Contains(auditOut.String(), cs[0].ID) {
		t.Fatalf("unexpected audit output:\n%s", auditOut.String())
	}

	st, err := store.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	evs, err := st.QueryEvents("smoke")
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) == 0 {
		t.Fatal("expected events persisted in SQLite")
	}
}
