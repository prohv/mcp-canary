package bench

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/hv/mcp-canary/internal/mcp"
	"github.com/hv/mcp-canary/internal/pii"
)

// CostReport holds measured latency percentiles and peak RSS.
type CostReport struct {
	StageADetect   LatencyStats `json:"stage_a_detect"`
	ProxyRoundtrip LatencyStats `json:"proxy_roundtrip"`
	PeakRSSBytes   uint64       `json:"peak_rss_bytes"`
	PeakRSSMB      float64      `json:"peak_rss_mb"`
}

// RunCost measures StageA.Detect and full B4 proxy roundtrip latencies for >= calls iterations.
func RunCost(calls int) CostReport {
	if calls < 1000 {
		calls = 1000
	}

	var det pii.StageA
	sample := []byte(`{"content":[{"type":"text","text":"contact c.0jd9px2yzk0jd9px@example.com or AKIALABNEBDBTEKA0NEB"}]}`)
	stageSamples := make([]float64, calls)
	for i := 0; i < calls; i++ {
		t0 := time.Now()
		_ = det.Detect(sample)
		stageSamples[i] = float64(time.Since(t0).Nanoseconds()) / 1e6
	}

	// Full B4 proxy roundtrip over stdio pipes.
	c2pR, c2pW := io.Pipe()
	p2cR, p2cW := io.Pipe()
	p2sR, p2sW := io.Pipe()
	s2pR, s2pW := io.Pipe()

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
				Result: json.RawMessage(`{"email":"c.0jd9px2yzk0jd9px@example.com"}`),
			})
		}
	}()

	go func() {
		defer p2cW.Close()
		defer p2sW.Close()
		v, _ := pii.NewVault(1 << 20)
		defer v.Close()
		gate := pii.NewGate([]pii.Rule{
			{Principal: "alice", Tenant: "acme", Source: "crm", Class: "EMAIL", Dest: "send_mail"},
		}, v)

		cBr := bufio.NewReader(c2pR)
		sBr := bufio.NewReader(s2pR)
		for {
			req, rawReq, err := mcp.ReadFrame(cBr)
			if err != nil {
				return
			}
			if req.Method == "tools/call" && len(req.Params) > 0 {
				rehydrated, _ := gate.Rehydrate(string(req.Params), pii.Key{
					Principal: "alice", Tenant: "acme", DestTool: req.ToolName(),
				})
				req.Params = json.RawMessage(rehydrated)
				rawReq, _ = json.Marshal(req)
			}
			if _, err := p2sW.Write(append(rawReq, '\n')); err != nil {
				return
			}
			_, rawResp, err := mcp.ReadFrame(sBr)
			if err != nil {
				return
			}
			s := string(rawResp)
			for _, sp := range det.Detect(rawResp) {
				if sp.Value == "" || !strings.Contains(s, sp.Value) {
					continue
				}
				surr := pii.Surrogate(sp.Class, []byte(sp.Value))
				if ph, err := v.Put([]byte(sp.Value), pii.Meta{
					Class: sp.Class, Tenant: "acme", SourceServer: "crm", Principal: "alice",
				}, surr); err == nil {
					s = strings.ReplaceAll(s, sp.Value, ph)
				}
			}
			if _, err := p2cW.Write(append([]byte(s), '\n')); err != nil {
				return
			}
		}
	}()

	tr := mcp.NewStdioTransport(p2cR, c2pW)
	ctx := context.Background()
	proxySamples := make([]float64, calls)
	req := &mcp.Frame{
		JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call",
		Params: json.RawMessage(`{"name":"get_user","arguments":{}}`),
	}
	for i := 0; i < calls; i++ {
		t0 := time.Now()
		_, _ = tr.Roundtrip(ctx, req)
		proxySamples[i] = float64(time.Since(t0).Nanoseconds()) / 1e6
	}
	_ = c2pW.Close()
	_ = p2sW.Close()

	rss := PeakRSSBytes()
	return CostReport{
		StageADetect:   SummarizeMs(stageSamples),
		ProxyRoundtrip: SummarizeMs(proxySamples),
		PeakRSSBytes:   rss,
		PeakRSSMB:      float64(rss) / (1024.0 * 1024.0),
	}
}
