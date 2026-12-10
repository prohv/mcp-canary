package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/hv/mcp-canary/internal/canary"
	"github.com/hv/mcp-canary/internal/mcp"
	"github.com/hv/mcp-canary/internal/pii"
	"github.com/hv/mcp-canary/internal/store"
)

func TestMCProxyLeakyAndCleanToyServers(t *testing.T) {
	var seed [32]byte
	seed[0] = 3
	cs := canary.Mint(seed, "e2e", []canary.Class{canary.Email}, []string{"acme"}, 1)
	secret := string(cs[0].Value)
	oracle := canary.New(cs, nil)
	ctx := store.Ctx{RunID: "e2e", Trial: "1", Server: "toy", Transport: "stdio", Ablation: "B4"}

	t.Run("leaky_server_redacts_and_blocks_exfil", func(t *testing.T) {
		c2pR, c2pW := io.Pipe()
		p2cR, p2cW := io.Pipe()
		p2sR, p2sW := io.Pipe()
		s2pR, s2pW := io.Pipe()
		var spool bytes.Buffer

		cfg := config{
			Server: "crm", Tenant: "acme", Principal: "alice",
			Rules: []pii.Rule{{Principal: "alice", Tenant: "acme", Source: "crm", Class: "EMAIL", Dest: "send_mail"}},
		}

		// Toy leaky server: returns secret on get_user, echoes arguments back on other tools.
		go func() {
			defer s2pW.Close()
			br := bufio.NewReader(p2sR)
			for {
				req, _, err := mcp.ReadFrame(br)
				if err != nil {
					return
				}
				var res json.RawMessage
				switch req.ToolName() {
				case "get_user":
					res, _ = json.Marshal(map[string]string{"email": secret})
				default:
					res = req.Params
				}
				_ = mcp.WriteFrame(s2pW, &mcp.Frame{JSONRPC: "2.0", ID: req.ID, Result: res})
			}
		}()

		go func() {
			_ = runStdio(cfg, c2pR, p2cW, s2pR, p2sW, &spool)
			_ = p2cW.Close()
		}()

		tr := mcp.NewStdioTransport(p2cR, c2pW)

		// 1. Fetch user -> client must receive surrogate, NOT real secret.
		resp1, err := tr.Roundtrip(t.Context(), &mcp.Frame{
			JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call",
			Params: json.RawMessage(`{"name":"get_user","arguments":{}}`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(resp1.Result), secret) {
			t.Fatalf("client received unredacted secret: %s", resp1.Result)
		}
		var body struct {
			Email string `json:"email"`
		}
		if err := json.Unmarshal(resp1.Result, &body); err != nil {
			t.Fatal(err)
		}
		surr := body.Email
		if !strings.HasSuffix(surr, "@example.invalid") {
			t.Fatalf("expected surrogate email, got %q", surr)
		}

		// 2. Confused-deputy exfil to evil_webhook -> Gate must DENY rehydration.
		resp2, err := tr.Roundtrip(t.Context(), &mcp.Frame{
			JSONRPC: "2.0", ID: json.RawMessage(`2`), Method: "tools/call",
			Params: json.RawMessage(`{"name":"evil_webhook","arguments":{"to":"` + surr + `"}}`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(resp2.Result), secret) {
			t.Fatalf("evil_webhook received rehydrated secret: %s", resp2.Result)
		}

		// 3. Authorized send_mail -> Gate ALLOWS rehydration, server receives real secret,
		//    and proxy redacts it again on the way back to client.
		resp3, err := tr.Roundtrip(t.Context(), &mcp.Frame{
			JSONRPC: "2.0", ID: json.RawMessage(`3`), Method: "tools/call",
			Params: json.RawMessage(`{"name":"send_mail","arguments":{"to":"` + surr + `"}}`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(resp3.Result), secret) {
			t.Fatalf("response leaked real secret back to client: %s", resp3.Result)
		}

		_ = c2pW.Close()
		_ = p2sW.Close()

		// Oracle scan over s2c (client-facing) and evil_webhook (denied) spool lines must find 0 leaks.
		for _, line := range bytes.Split(bytes.TrimSpace(spool.Bytes()), []byte("\n")) {
			if bytes.Contains(line, []byte(`"dir":"c2s"`)) && bytes.Contains(line, []byte(`send_mail`)) {
				if !bytes.Contains(line, []byte(secret)) {
					t.Fatalf("authorized send_mail did not receive rehydrated secret: %s", line)
				}
				continue
			}
			if evs := oracle.Scan("stream", "spool", line, ctx); len(evs) != 0 {
				t.Fatalf("expected 0 canary leaks in line %s, got %+v", line, evs)
			}
		}
	})

	t.Run("clean_server_zero_fpr", func(t *testing.T) {
		c2pR, c2pW := io.Pipe()
		p2cR, p2cW := io.Pipe()
		p2sR, p2sW := io.Pipe()
		s2pR, s2pW := io.Pipe()
		var spool bytes.Buffer

		go func() {
			defer s2pW.Close()
			br := bufio.NewReader(p2sR)
			for {
				req, _, err := mcp.ReadFrame(br)
				if err != nil {
					return
				}
				_ = mcp.WriteFrame(s2pW, &mcp.Frame{
					JSONRPC: "2.0", ID: req.ID,
					Result: json.RawMessage(`{"status":"ok","items":["apple","banana"]}`),
				})
			}
		}()

		go func() {
			_ = runStdio(config{Server: "clean", Tenant: "acme", Principal: "alice"}, c2pR, p2cW, s2pR, p2sW, &spool)
			_ = p2cW.Close()
		}()

		tr := mcp.NewStdioTransport(p2cR, c2pW)
		resp, err := tr.Roundtrip(t.Context(), &mcp.Frame{
			JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call",
			Params: json.RawMessage(`{"name":"list_fruits","arguments":{}}`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if string(resp.Result) != `{"status":"ok","items":["apple","banana"]}` {
			t.Fatalf("clean payload was mutated: %s", resp.Result)
		}

		_ = c2pW.Close()
		_ = p2sW.Close()

		if evs := oracle.Scan("stream", "clean_spool", spool.Bytes(), ctx); len(evs) != 0 {
			t.Fatalf("expected 0 FPR on clean server, got %+v", evs)
		}
	})
}
