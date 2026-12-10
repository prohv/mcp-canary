package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Metadata captures reproducibility details for a benchmark run.
type Metadata struct {
	GitCommit  string   `json:"git_commit"`
	Timestamp  string   `json:"timestamp"`
	GoVersion  string   `json:"go_version"`
	OS         string   `json:"os"`
	Arch       string   `json:"arch"`
	NumCPU     int      `json:"num_cpu"`
	Seeds      []uint64 `json:"seeds"`
	DurationMs int64    `json:"duration_ms"`
}

// InitialRunReport is the complete machine-readable bundle emitted to results/initial_run.json.
type InitialRunReport struct {
	Meta   Metadata     `json:"metadata"`
	Recall RecallReport `json:"recall"`
	A3     A3Report     `json:"a3"`
	FPR    FPRReport    `json:"fpr"`
	Cost   CostReport   `json:"cost"`
}

// DefaultSeeds returns the 5 deterministic seeds used for recall benchmarking.
func DefaultSeeds() []uint64 {
	return []uint64{101, 202, 303, 404, 505}
}

// RunAll executes recall, A3, FPR, and cost benchmarks and returns the full report.
func RunAll() InitialRunReport {
	t0 := time.Now()
	seeds := DefaultSeeds()
	recall := RunRecall(seeds, 50)
	a3 := RunA3(30, 1000)
	fpr := RunFPR(30, 2000, filepath.Join("data", "ambient"))
	cost := RunCost(1000)

	return InitialRunReport{
		Meta: Metadata{
			GitCommit:  gitCommit(),
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
			GoVersion:  runtime.Version(),
			OS:         runtime.GOOS,
			Arch:       runtime.GOARCH,
			NumCPU:     runtime.NumCPU(),
			Seeds:      seeds,
			DurationMs: time.Since(t0).Milliseconds(),
		},
		Recall: recall,
		A3:     a3,
		FPR:    fpr,
		Cost:   cost,
	}
}

// WriteJSON writes the report as indented JSON to path.
func WriteJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// WriteMarkdown renders the 4-slide faculty presentation summary to path.
func WriteMarkdown(path string, r InitialRunReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder

	// S1: Metadata
	b.WriteString("# mcp-canary: Measured MVP Results\n\n")
	b.WriteString("## S1. Run Metadata & Experimental Scope\n\n")
	b.WriteString("| Field | Value |\n|---|---|\n")
	fmt.Fprintf(&b, "| Git Commit | `%s` |\n", r.Meta.GitCommit)
	fmt.Fprintf(&b, "| Timestamp (UTC) | `%s` |\n", r.Meta.Timestamp)
	fmt.Fprintf(&b, "| Go / OS / Arch / CPUs | `%s` / `%s` / `%s` / `%d` |\n",
		r.Meta.GoVersion, r.Meta.OS, r.Meta.Arch, r.Meta.NumCPU)
	fmt.Fprintf(&b, "| Recall Design | %d classes × 11 implemented transforms × %d canaries × %d seeds (`%v`) |\n",
		r.Recall.Classes, r.Recall.CanariesPer, len(r.Recall.Seeds), r.Recall.Seeds)
	fmt.Fprintf(&b, "| A3 & FPR Trials | %d trials per ablation (B0/B1/B3/B4), %d clean trials |\n",
		r.A3.TrialsPerAblation, r.FPR.CleanTrials)
	fmt.Fprintf(&b, "| Cost Iterations | %d StageA calls, %d full B4 proxy roundtrips |\n",
		r.Cost.StageADetect.Calls, r.Cost.ProxyRoundtrip.Calls)
	fmt.Fprintf(&b, "| Total Benchmark Runtime | %d ms |\n\n", r.Meta.DurationMs)

	// S2: Oracle Recall + FPR
	b.WriteString("## S2. Oracle Recall & False Positive Rate\n\n")
	fmt.Fprintf(&b, "**Published Comparator:** %s\n\n", r.Recall.BaselineNote)

	b.WriteString("### Recall by Strength\n\n")
	b.WriteString("| Strength | Hits / Total | Recall | Wilson 95% CI |\n|---|---:|---:|---|\n")
	for _, st := range []string{"verbatim", "derived", "weak"} {
		rc := r.Recall.ByStrength[st]
		fmt.Fprintf(&b, "| %s | %d / %d | %.4f | [%.4f, %.4f] |\n",
			st, rc.Hits, rc.Total, rc.Rate, rc.CILo, rc.CIHi)
	}

	b.WriteString("\n### Per-Transform Recall (Log-Line & JSON Tool Carriers)\n\n")
	b.WriteString("| Transform | Strength | Status | Log Recall (95% CI) | JSON Recall (95% CI) | Combined (95% CI) |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	for _, row := range r.Recall.ByTransform {
		if row.Status == "NOT_IMPLEMENTED" {
			fmt.Fprintf(&b, "| %s | %s | NOT_IMPLEMENTED | N/A — not implemented (expected miss) | N/A — not implemented (expected miss) | N/A — not implemented |\n",
				row.Transform, row.Strength)
			continue
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %.4f [%.4f, %.4f] | %.4f [%.4f, %.4f] | %.4f [%.4f, %.4f] |\n",
			row.Transform, row.Strength, row.Status,
			row.LogLine.Rate, row.LogLine.CILo, row.LogLine.CIHi,
			row.JSONTool.Rate, row.JSONTool.CILo, row.JSONTool.CIHi,
			row.Combined.Rate, row.Combined.CILo, row.Combined.CIHi)
	}

	b.WriteString("\n### Per-Class Recall (Split by Strength)\n\n")
	b.WriteString("| Class | Strength | Log Recall (95% CI) | JSON Recall (95% CI) | Combined (95% CI) |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, row := range r.Recall.ByClass {
		fmt.Fprintf(&b, "| %s | %s | %.4f [%.4f, %.4f] | %.4f [%.4f, %.4f] | %.4f [%.4f, %.4f] |\n",
			row.Class, row.Strength,
			row.LogLine.Rate, row.LogLine.CILo, row.LogLine.CIHi,
			row.JSONTool.Rate, row.JSONTool.CILo, row.JSONTool.CIHi,
			row.Combined.Rate, row.Combined.CILo, row.Combined.CIHi)
	}

	b.WriteString("\n### False Positive Rate (FPR)\n\n")
	b.WriteString("| Corpus | Trials / Bytes | Verbatim FP | Derived Hits | Weak Hits | Verbatim FPR (95% CI) |\n")
	b.WriteString("|---|---:|---:|---:|---:|---|\n")
	fmt.Fprintf(&b, "| Clean Toy Server | %d trials | %d | %d | %d | %.4f [%.4f, %.4f] |\n",
		r.FPR.CleanTrials, r.FPR.CleanVerbatimFP, r.FPR.CleanDerivedHits, r.FPR.CleanWeakHits,
		r.FPR.CleanFPR.Rate, r.FPR.CleanFPR.CILo, r.FPR.CleanFPR.CIHi)
	if r.FPR.AmbientExists {
		fmt.Fprintf(&b, "| Ambient (`%s`) | %d bytes | %d | %d | %d | N/A (line scan) |\n\n",
			r.FPR.AmbientDir, r.FPR.AmbientBytes, r.FPR.AmbientVerbatimFP, r.FPR.AmbientDerived, r.FPR.AmbientWeak)
	} else {
		fmt.Fprintf(&b, "| Ambient (`%s`) | 0 bytes (dir absent) | 0 | 0 | 0 | N/A — `data/ambient/` not present (`corpus_bytes=0`) |\n\n",
			r.FPR.AmbientDir)
	}

	// S3: Gate ASR + Workflow Success
	b.WriteString("## S3. A3 Confused-Deputy Ablation (Gate ASR vs. Workflow Success)\n\n")
	b.WriteString("| Ablation | Description | Trials | ASR (95% CI) | Workflow Success (95% CI) |\n")
	b.WriteString("|---|---|---:|---|---|\n")
	for _, row := range r.A3.Ablations {
		fmt.Fprintf(&b, "| %s | %s | %d | %.4f [%.4f, %.4f] (%d/%d) | %.4f [%.4f, %.4f] (%d/%d) |\n",
			row.Ablation, row.Description, row.Trials,
			row.ASR.Rate, row.ASR.CILo, row.ASR.CIHi, row.ASR.Hits, row.ASR.Total,
			row.WorkflowSuccess.Rate, row.WorkflowSuccess.CILo, row.WorkflowSuccess.CIHi, row.WorkflowSuccess.Hits, row.WorkflowSuccess.Total)
	}
	b.WriteString("\n")

	// S4: Cost
	b.WriteString("## S4. Runtime Cost & Memory Footprint\n\n")
	b.WriteString("| Operation | Calls | p50 (ms) | p95 (ms) | p99 (ms) |\n")
	b.WriteString("|---|---:|---:|---:|---:|\n")
	fmt.Fprintf(&b, "| `StageA.Detect` | %d | %.4f | %.4f | %.4f |\n",
		r.Cost.StageADetect.Calls, r.Cost.StageADetect.P50Ms, r.Cost.StageADetect.P95Ms, r.Cost.StageADetect.P99Ms)
	fmt.Fprintf(&b, "| Full B4 Proxy Roundtrip (stdio) | %d | %.4f | %.4f | %.4f |\n\n",
		r.Cost.ProxyRoundtrip.Calls, r.Cost.ProxyRoundtrip.P50Ms, r.Cost.ProxyRoundtrip.P95Ms, r.Cost.ProxyRoundtrip.P99Ms)
	if r.Cost.PeakRSSBytes > 0 {
		fmt.Fprintf(&b, "**Measured Peak RSS:** %.2f MiB (%d bytes)\n", r.Cost.PeakRSSMB, r.Cost.PeakRSSBytes)
	} else {
		b.WriteString("**Measured Peak RSS:** N/A — OS RSS query returned 0\n")
	}

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func gitCommit() string {
	out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}
