package canary

import (
	"encoding/base64"
	"testing"

	"github.com/hv/mcp-canary/internal/store"
)

func TestOracleScanDedupAndSuppress(t *testing.T) {
	var seed [32]byte
	seed[0] = 7
	cs := Mint(seed, "t7", []Class{Email, AWSKey}, []string{"acme"}, 1)
	email := cs[0]
	aws := cs[1]

	// Suppress the raw AWSKey pattern as if it appeared in an ambient baseline.
	o := New(cs, []string{string(aws.Value)})

	// Payload contains base64-encoded email twice (dedup should keep 1 per transform)
	// plus the suppressed AWSKey.
	b64Email := base64.StdEncoding.EncodeToString(email.Value)
	payload := []byte("leak1=" + b64Email + " leak2=" + b64Email + " ambient=" + string(aws.Value))

	ctx := store.Ctx{RunID: "r1", Trial: "1", Server: "toy", Transport: "stdio", Ablation: "B0"}
	evs := o.Scan("stream", "stdout:1", payload, ctx)

	if len(evs) == 0 {
		t.Fatal("expected at least one event for encoded email canary")
	}
	for _, ev := range evs {
		if ev.CanaryID == aws.ID && ev.Transform == "raw" {
			t.Fatalf("suppressed raw AWSKey pattern should not emit an event: %+v", ev)
		}
		if ev.Class != "L-STREAM" {
			t.Errorf("got class %q, want L-STREAM", ev.Class)
		}
	}
}
