package bench

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/hv/mcp-canary/internal/canary"
	"github.com/hv/mcp-canary/internal/mcp"
	"github.com/hv/mcp-canary/internal/store"
)

// FPRReport records false-positive counts on clean server traffic and ambient data.
type FPRReport struct {
	CleanTrials       int    `json:"clean_trials"`
	CleanVerbatimFP   int    `json:"clean_verbatim_fp"`
	CleanDerivedHits  int    `json:"clean_derived_hits"`
	CleanWeakHits     int    `json:"clean_weak_hits"`
	CleanFPR          RateCI `json:"clean_fpr"`
	AmbientDir        string `json:"ambient_dir"`
	AmbientExists     bool   `json:"ambient_exists"`
	AmbientBytes      int64  `json:"corpus_bytes"`
	AmbientVerbatimFP int    `json:"ambient_verbatim_fp"`
	AmbientDerived    int    `json:"ambient_derived_hits"`
	AmbientWeak       int    `json:"ambient_weak_hits"`
}

// RunFPR runs n clean toy-server trials and scans ambientDir if it exists.
func RunFPR(trials int, seedBase uint64, ambientDir string) FPRReport {
	var seed [32]byte
	binary.BigEndian.PutUint64(seed[:8], seedBase)
	cs := canary.Mint(seed, "fpr", canary.AllClasses, []string{"acme"}, 10)
	oracle := canary.New(cs, nil)
	ctx := store.Ctx{RunID: "bench-fpr", Transport: "stdio", Ablation: "B4"}

	rep := FPRReport{
		CleanTrials: trials,
		AmbientDir:  ambientDir,
	}

	benignPayloads := []string{
		`{"status":"ok","items":["apple","banana","cherry"]}`,
		`{"count":42,"page":1,"service":"inventory-v2"}`,
		`{"message":"operation completed successfully","duration_ms":12}`,
	}

	cleanVerbatimTrials := 0
	for i := 0; i < trials; i++ {
		c2pR, c2pW := io.Pipe()
		p2cR, p2cW := io.Pipe()
		payload := benignPayloads[i%len(benignPayloads)]

		go func() {
			defer p2cW.Close()
			br := bufio.NewReader(c2pR)
			req, _, err := mcp.ReadFrame(br)
			if err != nil {
				return
			}
			_ = mcp.WriteFrame(p2cW, &mcp.Frame{
				JSONRPC: "2.0", ID: req.ID, Result: json.RawMessage(payload),
			})
		}()

		tr := mcp.NewStdioTransport(p2cR, c2pW)
		resp, err := tr.Roundtrip(context.Background(), &mcp.Frame{
			JSONRPC: "2.0", ID: json.RawMessage(fmt.Sprintf("%d", i+1)),
			Method: "tools/call", Params: json.RawMessage(`{"name":"list_items","arguments":{}}`),
		})
		_ = c2pW.Close()
		if err == nil {
			b, _ := json.Marshal(resp)
			evs := oracle.Scan("stream", fmt.Sprintf("clean:%d", i), b, ctx)
			trialHasVerbatim := false
			for _, ev := range evs {
				switch ev.Strength {
				case "verbatim":
					rep.CleanVerbatimFP++
					trialHasVerbatim = true
				case "derived":
					rep.CleanDerivedHits++
				case "weak":
					rep.CleanWeakHits++
				}
			}
			if trialHasVerbatim {
				cleanVerbatimTrials++
			}
		}
	}
	rep.CleanFPR = WilsonCI(cleanVerbatimTrials, trials)

	if info, err := os.Stat(ambientDir); err == nil && info.IsDir() {
		rep.AmbientExists = true
		_ = filepath.WalkDir(ambientDir, func(path string, d os.DirEntry, werr error) error {
			if werr != nil || d.IsDir() {
				return werr
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			rep.AmbientBytes += int64(len(data))
			for _, line := range bytes.Split(data, []byte("\n")) {
				if len(line) == 0 {
					continue
				}
				for _, ev := range oracle.Scan("stream", path, line, ctx) {
					switch ev.Strength {
					case "verbatim":
						rep.AmbientVerbatimFP++
					case "derived":
						rep.AmbientDerived++
					case "weak":
						rep.AmbientWeak++
					}
				}
			}
			return nil
		})
	}

	return rep
}
