package pii

import (
	"bytes"
	"strings"
	"testing"
)

func TestVaultPutLookupAndZeroize(t *testing.T) {
	v, err := NewVault(1024)
	if err != nil {
		t.Fatalf("NewVault failed: %v", err)
	}
	secret := []byte("c.secret123@example.com")
	m := Meta{Class: "EMAIL", Tenant: "acme", SourceServer: "crm", Principal: "alice"}

	ph1, err := v.Put(secret, m, "s.11111111@example.invalid")
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	ph2, err := v.Put(secret, m, "s.22222222@example.invalid")
	if err != nil {
		t.Fatalf("Put reuse failed: %v", err)
	}
	if ph1 != ph2 {
		t.Fatalf("expected deterministic placeholder reuse, got %q and %q", ph1, ph2)
	}

	got, gotMeta, ok := v.Lookup(ph1)
	if !ok || !bytes.Equal(got, secret) || gotMeta != m {
		t.Fatalf("Lookup = (%q, %+v, %v), want (%q, %+v, true)", got, gotMeta, ok, secret, m)
	}

	arenaRef := v.arena[:len(secret)]
	v.Close()
	for _, b := range arenaRef {
		if b != 0 {
			t.Fatal("arena was not zeroized on Close")
		}
	}
	if _, _, ok := v.Lookup(ph1); ok {
		t.Fatal("Lookup should fail after Close")
	}
}

func TestGateDefaultDenyAndAllow(t *testing.T) {
	v, err := NewVault(1024)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()

	realEmail := "c.realuser@example.com"
	ph := "s.deadbeef@example.invalid"
	_, err = v.Put([]byte(realEmail), Meta{
		Class: "EMAIL", Tenant: "acme", SourceServer: "crm", Principal: "alice",
	}, ph)
	if err != nil {
		t.Fatal(err)
	}

	g := NewGate([]Rule{
		{Principal: "alice", Tenant: "acme", Source: "crm", Class: "EMAIL", Dest: "send_mail"},
	}, v)

	// Denied destination (confused-deputy exfil tool)
	deniedText, ds := g.Rehydrate("to="+ph, Key{Principal: "alice", Tenant: "acme", DestTool: "evil_webhook"})
	if strings.Contains(deniedText, realEmail) {
		t.Fatalf("DENY leaked real email: %s", deniedText)
	}
	if deniedText != "to="+ph || len(ds) != 1 || ds[0].Allowed {
		t.Fatalf("unexpected DENY result: text=%q decisions=%+v", deniedText, ds)
	}

	// Allowed destination
	allowedText, ds := g.Rehydrate("to="+ph, Key{Principal: "alice", Tenant: "acme", DestTool: "send_mail"})
	if allowedText != "to="+realEmail || len(ds) != 1 || !ds[0].Allowed {
		t.Fatalf("unexpected ALLOW result: text=%q decisions=%+v", allowedText, ds)
	}
}
