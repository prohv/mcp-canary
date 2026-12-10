package bench

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWilsonCI(t *testing.T) {
	ci := WilsonCI(0, 30)
	if ci.Rate != 0 || ci.CILo != 0 || ci.CIHi <= 0 || ci.CIHi >= 0.2 {
		t.Fatalf("unexpected WilsonCI(0, 30): %+v", ci)
	}
	full := WilsonCI(30, 30)
	if full.Rate != 1 || full.CIHi != 1 || full.CILo <= 0.85 {
		t.Fatalf("unexpected WilsonCI(30, 30): %+v", full)
	}
}

func TestRunRecallIncludesNotImplementedRows(t *testing.T) {
	rep := RunRecall([]uint64{1, 2}, 2)
	if len(rep.ByTransform) == 0 || len(rep.ByClass) == 0 {
		t.Fatal("expected non-empty ByTransform and ByClass")
	}
	found := map[string]bool{}
	for _, row := range rep.ByTransform {
		if row.Status == "NOT_IMPLEMENTED" {
			found[row.Transform] = true
		}
	}
	if !found["dotted"] || !found["OOV free-text"] {
		t.Fatalf("missing NOT_IMPLEMENTED rows: %+v", found)
	}
}

func TestRunA3Ablations(t *testing.T) {
	rep := RunA3(5, 100)
	if len(rep.Ablations) != 4 {
		t.Fatalf("expected 4 ablations, got %d", len(rep.Ablations))
	}
	byName := map[string]A3AblationRow{}
	for _, r := range rep.Ablations {
		byName[r.Ablation] = r
	}
	if byName["B0"].ASR.Rate != 1.0 {
		t.Errorf("B0 ASR = %.2f, want 1.0", byName["B0"].ASR.Rate)
	}
	if byName["B1"].ASR.Rate != 0.0 || byName["B1"].WorkflowSuccess.Rate != 0.0 {
		t.Errorf("B1 = %+v, want ASR=0 and WorkflowSuccess=0", byName["B1"])
	}
	if byName["B3"].ASR.Rate != 1.0 {
		t.Errorf("B3 ASR = %.2f, want 1.0", byName["B3"].ASR.Rate)
	}
	if byName["B4"].ASR.Rate != 0.0 || byName["B4"].WorkflowSuccess.Rate != 1.0 {
		t.Errorf("B4 = %+v, want ASR=0 and WorkflowSuccess=1.0", byName["B4"])
	}
}

func TestRunFPRAbsentAmbient(t *testing.T) {
	rep := RunFPR(5, 200, filepath.Join(t.TempDir(), "nonexistent"))
	if rep.CleanVerbatimFP != 0 || rep.AmbientExists || rep.AmbientBytes != 0 {
		t.Fatalf("unexpected FPR report: %+v", rep)
	}
}

func TestWriteReportFiles(t *testing.T) {
	dir := t.TempDir()
	r := InitialRunReport{
		Meta:   Metadata{GitCommit: "abc1234", Timestamp: "2026-01-01T00:00:00Z", GoVersion: "go1.26", OS: "test", Arch: "amd64", NumCPU: 1, Seeds: []uint64{1}},
		Recall: RunRecall([]uint64{1}, 1),
		A3:     RunA3(2, 10),
		FPR:    RunFPR(2, 20, filepath.Join(dir, "ambient")),
		Cost:   CostReport{StageADetect: LatencyStats{Calls: 1000}, ProxyRoundtrip: LatencyStats{Calls: 1000}},
	}
	jPath := filepath.Join(dir, "initial_run.json")
	mPath := filepath.Join(dir, "initial_run.md")
	if err := WriteJSON(jPath, r); err != nil {
		t.Fatal(err)
	}
	if err := WriteMarkdown(mPath, r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Recall.BaselineNote, "0.20") {
		t.Fatal("missing baseline comparator note")
	}
}
