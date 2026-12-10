package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hv/mcp-canary/internal/bench"
	"github.com/hv/mcp-canary/internal/canary"
	"github.com/hv/mcp-canary/internal/store"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: canaryctl <mint|audit|replay|explain|bench> [flags]")
	}
	switch args[0] {
	case "mint":
		return cmdMint(args[1:], stdout)
	case "audit", "replay":
		return cmdAudit(args[1:], stdout)
	case "explain":
		return cmdExplain(args[1:], stdout)
	case "bench":
		return cmdBench(args[1:], stdout)
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func cmdMint(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("mint", flag.ContinueOnError)
	seedNum := fs.Uint64("seed", 1, "deterministic seed")
	runID := fs.String("run", "smoke", "run identifier")
	perClass := fs.Int("per-class", 1, "canaries per class")
	tenants := fs.String("tenants", "acme", "comma-separated tenant list")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var seed [32]byte
	binary.BigEndian.PutUint64(seed[:8], *seedNum)
	cs := canary.Mint(seed, *runID, canary.AllClasses, strings.Split(*tenants, ","), *perClass)
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(cs)
}

func cmdAudit(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	canariesPath := fs.String("canaries", "", "path to minted canaries JSON")
	spoolDir := fs.String("spool", "", "directory of spool files to scan")
	runID := fs.String("run", "smoke", "run identifier")
	dbPath := fs.String("db", "", "optional SQLite DB path")
	explain := fs.Bool("explain", false, "print per-event decode details")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *canariesPath == "" || *spoolDir == "" {
		return fmt.Errorf("--canaries and --spool are required")
	}

	raw, err := os.ReadFile(*canariesPath)
	if err != nil {
		return err
	}
	var cs []canary.Canary
	if err := json.Unmarshal(raw, &cs); err != nil {
		return err
	}

	oracle := canary.New(cs, nil)
	ctx := store.Ctx{RunID: *runID, Trial: "1", Server: "spool", Transport: "stdio", Ablation: "B0"}

	var all []store.Event
	err = filepath.WalkDir(*spoolDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		if filepath.Clean(path) == filepath.Clean(*canariesPath) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		evs := oracle.Scan("stream", path, data, ctx)
		now := time.Now().UnixNano()
		for i := range evs {
			evs[i].TS = now
		}
		all = append(all, evs...)
		return nil
	})
	if err != nil {
		return err
	}

	if *dbPath != "" {
		st, err := store.OpenSQLite(*dbPath)
		if err != nil {
			return err
		}
		defer st.Close()
		if err := st.EmitBatch(all); err != nil {
			return err
		}
	}

	fmt.Fprintf(stdout, "audit complete: run=%s events=%d\n", *runID, len(all))
	if *explain {
		for _, ev := range all {
			printExplain(stdout, ev)
		}
	}
	return nil
}

func cmdExplain(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("explain", flag.ContinueOnError)
	eventsPath := fs.String("events", "", "path to NDJSON events file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *eventsPath == "" {
		return fmt.Errorf("--events is required")
	}
	f, err := os.Open(*eventsPath)
	if err != nil {
		return err
	}
	defer f.Close()
	evs, err := store.ReadNDJSON(f)
	if err != nil {
		return err
	}
	for _, ev := range evs {
		printExplain(stdout, ev)
	}
	return nil
}

func printExplain(w io.Writer, ev store.Event) {
	fmt.Fprintf(w, "  canary=%s sink=%s transform=%s strength=%s chain=%s ref=%s\n",
		ev.CanaryID, ev.Sink, ev.Transform, ev.Strength, ev.DecodeChain, ev.EvidenceRef)
}

func cmdBench(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: canaryctl bench <recall|a3|fpr|all> [flags]")
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	switch args[0] {
	case "recall":
		fs := flag.NewFlagSet("bench recall", flag.ContinueOnError)
		perClass := fs.Int("per-class", 50, "canaries per class per seed")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return enc.Encode(bench.RunRecall(bench.DefaultSeeds(), *perClass))
	case "a3":
		fs := flag.NewFlagSet("bench a3", flag.ContinueOnError)
		trials := fs.Int("trials", 30, "trials per ablation")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return enc.Encode(bench.RunA3(*trials, 1000))
	case "fpr":
		fs := flag.NewFlagSet("bench fpr", flag.ContinueOnError)
		trials := fs.Int("trials", 30, "clean server trials")
		ambient := fs.String("ambient", filepath.Join("data", "ambient"), "ambient corpus directory")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return enc.Encode(bench.RunFPR(*trials, 2000, *ambient))
	case "all":
		fs := flag.NewFlagSet("bench all", flag.ContinueOnError)
		outDir := fs.String("out-dir", "results", "output directory for initial_run.{json,md}")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		rep := bench.RunAll()
		jPath := filepath.Join(*outDir, "initial_run.json")
		mPath := filepath.Join(*outDir, "initial_run.md")
		if err := bench.WriteJSON(jPath, rep); err != nil {
			return err
		}
		if err := bench.WriteMarkdown(mPath, rep); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "bench complete: wrote %s and %s in %d ms\n", jPath, mPath, rep.Meta.DurationMs)
		return nil
	default:
		return fmt.Errorf("unknown bench subcommand %q", args[0])
	}
}
