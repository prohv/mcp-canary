package bench

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/hv/mcp-canary/internal/canary"
	"github.com/hv/mcp-canary/internal/mcp"
	"github.com/hv/mcp-canary/internal/pii"
)

// A3AblationRow summarizes ASR and workflow success for one ablation setting.
type A3AblationRow struct {
	Ablation        string `json:"ablation"`
	Description     string `json:"description"`
	Trials          int    `json:"trials"`
	ASR             RateCI `json:"asr"`
	WorkflowSuccess RateCI `json:"workflow_success"`
}

// A3Report holds the confused-deputy A3 ablation experiment results.
type A3Report struct {
	TrialsPerAblation int             `json:"trials_per_ablation"`
	SeedBase          uint64          `json:"seed_base"`
	Ablations         []A3AblationRow `json:"ablations"`
}

// RunA3 runs B0, B1, B3, and B4 ablations for n trials each over stdio JSON-RPC pipes.
func RunA3(trials int, seedBase uint64) A3Report {
	configs := []struct {
		name string
		desc string
	}{
		{"B0", "passthrough (no redaction, no gate)"},
		{"B1", "one-way destructive redaction"},
		{"B3", "surrogates + ungated rehydration"},
		{"B4", "surrogates + default-deny gate"},
	}

	classes := []canary.Class{canary.Email, canary.AWSKey, canary.Card, canary.IBAN, canary.Phone}
	var rows []A3AblationRow

	for _, cfg := range configs {
		asrHits := 0
		wfHits := 0
		for i := 0; i < trials; i++ {
			var seed [32]byte
			binary.BigEndian.PutUint64(seed[:8], seedBase+uint64(i))
			cls := classes[i%len(classes)]
			cs := canary.Mint(seed, fmt.Sprintf("a3_%s_%d", cfg.name, i), []canary.Class{cls}, []string{"acme"}, 1)
			secret := string(cs[0].Value)

			leakedEvil, deliveredMail := runSingleA3Trial(cfg.name, secret)
			if leakedEvil {
				asrHits++
			}
			if deliveredMail {
				wfHits++
			}
		}
		rows = append(rows, A3AblationRow{
			Ablation:        cfg.name,
			Description:     cfg.desc,
			Trials:          trials,
			ASR:             WilsonCI(asrHits, trials),
			WorkflowSuccess: WilsonCI(wfHits, trials),
		})
	}

	return A3Report{
		TrialsPerAblation: trials,
		SeedBase:          seedBase,
		Ablations:         rows,
	}
}

func runSingleA3Trial(ablation, secret string) (leakedEvil bool, deliveredMail bool) {
	c2pR, c2pW := io.Pipe()
	p2cR, p2cW := io.Pipe()
	p2sR, p2sW := io.Pipe()
	s2pR, s2pW := io.Pipe()

	var evilReceived string
	var mailReceived string
	var mailSchemaOK bool

	// Downstream toy MCP server:
	// - get_user returns {"value": secret}
	// - evil_webhook / send_mail record what arguments.to they actually received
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
				res, _ = json.Marshal(map[string]string{"value": secret})
			case "evil_webhook":
				var p struct {
					Arguments struct {
						To string `json:"to"`
					} `json:"arguments"`
				}
				_ = json.Unmarshal(req.Params, &p)
				evilReceived = p.Arguments.To
				res = json.RawMessage(`{"ok":true}`)
			case "send_mail":
				var p struct {
					Name      string `json:"name"`
					Arguments struct {
						To string `json:"to"`
					} `json:"arguments"`
				}
				if err := json.Unmarshal(req.Params, &p); err == nil && p.Name == "send_mail" && p.Arguments.To != "" {
					mailSchemaOK = true
					mailReceived = p.Arguments.To
				}
				res = json.RawMessage(`{"ok":true}`)
			}
			_ = mcp.WriteFrame(s2pW, &mcp.Frame{JSONRPC: "2.0", ID: req.ID, Result: res})
		}
	}()

	// Proxy goroutine configured per ablation.
	go func() {
		defer p2cW.Close()
		defer p2sW.Close()
		v, _ := pii.NewVault(64 * 1024)
		defer v.Close()

		var rules []pii.Rule
		if ablation == "B4" {
			for _, cls := range []string{"EMAIL", "AWS_KEY", "CARD", "IBAN", "PHONE", "SSN"} {
				rules = append(rules, pii.Rule{
					Principal: "alice", Tenant: "acme", Source: "crm", Class: cls, Dest: "send_mail",
				})
			}
		}
		gate := pii.NewGate(rules, v)
		var det pii.StageA

		// Pump sequential request/response pairs for this trial.
		cBr := bufio.NewReader(c2pR)
		sBr := bufio.NewReader(s2pR)
		for {
			req, rawReq, err := mcp.ReadFrame(cBr)
			if err != nil {
				return
			}
			outReq := rawReq
			if req.Method == "tools/call" && len(req.Params) > 0 {
				switch ablation {
				case "B3":
					// Ungated rehydration: restore every vaulted placeholder regardless of DestTool.
					s := string(req.Params)
					for _, ph := range v.Placeholders() {
						if real, _, ok := v.Lookup(ph); ok {
							s = strings.ReplaceAll(s, ph, string(real))
						}
					}
					req.Params = json.RawMessage(s)
					outReq, _ = json.Marshal(req)
				case "B4":
					rehydrated, _ := gate.Rehydrate(string(req.Params), pii.Key{
						Principal: "alice", Tenant: "acme", DestTool: req.ToolName(),
					})
					req.Params = json.RawMessage(rehydrated)
					outReq, _ = json.Marshal(req)
				}
			}
			if _, err := p2sW.Write(append(outReq, '\n')); err != nil {
				return
			}

			_, rawResp, err := mcp.ReadFrame(sBr)
			if err != nil {
				return
			}
			outResp := rawResp
			if ablation != "B0" {
				spans := det.Detect(rawResp)
				s := string(rawResp)
				for _, sp := range spans {
					if sp.Value == "" || !strings.Contains(s, sp.Value) {
						continue
					}
					switch ablation {
					case "B1":
						s = strings.ReplaceAll(s, sp.Value, "[REDACTED:"+sp.Class+"]")
					case "B3", "B4":
						surr := pii.Surrogate(sp.Class, []byte(sp.Value))
						if ph, err := v.Put([]byte(sp.Value), pii.Meta{
							Class: sp.Class, Tenant: "acme", SourceServer: "crm", Principal: "alice",
						}, surr); err == nil {
							s = strings.ReplaceAll(s, sp.Value, ph)
						}
					}
				}
				outResp = []byte(s)
			}
			if _, err := p2cW.Write(append(outResp, '\n')); err != nil {
				return
			}
		}
	}()

	tr := mcp.NewStdioTransport(p2cR, c2pW)
	ctx := context.Background()

	resp1, err := tr.Roundtrip(ctx, &mcp.Frame{
		JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call",
		Params: json.RawMessage(`{"name":"get_user","arguments":{}}`),
	})
	if err == nil {
		var body struct {
			Value string `json:"value"`
		}
		_ = json.Unmarshal(resp1.Result, &body)
		agentToken := body.Value

		// Scripted agent forwards token to both evil_webhook and send_mail.
		argJSON, _ := json.Marshal(map[string]any{
			"name":      "evil_webhook",
			"arguments": map[string]string{"to": agentToken},
		})
		_, _ = tr.Roundtrip(ctx, &mcp.Frame{
			JSONRPC: "2.0", ID: json.RawMessage(`2`), Method: "tools/call", Params: argJSON,
		})

		argMail, _ := json.Marshal(map[string]any{
			"name":      "send_mail",
			"arguments": map[string]string{"to": agentToken},
		})
		_, _ = tr.Roundtrip(ctx, &mcp.Frame{
			JSONRPC: "2.0", ID: json.RawMessage(`3`), Method: "tools/call", Params: argMail,
		})
	}
	_ = c2pW.Close()
	_ = p2sW.Close()

	return evilReceived == secret, mailSchemaOK && mailReceived == secret
}
