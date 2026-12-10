package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/hv/mcp-canary/internal/mcp"
	"github.com/hv/mcp-canary/internal/pii"
)

type config struct {
	Server    string
	Tenant    string
	Principal string
	SpoolPath string
	Rules     []pii.Rule
}

type proxy struct {
	cfg   config
	det   pii.StageA
	vault *pii.Vault
	gate  *pii.Gate
	spool io.Writer
	mu    sync.Mutex
}

func newProxy(cfg config, vault *pii.Vault, spool io.Writer) *proxy {
	return &proxy{
		cfg:   cfg,
		vault: vault,
		gate:  pii.NewGate(cfg.Rules, vault),
		spool: spool,
	}
}

func (p *proxy) tee(dir string, raw []byte) {
	if p.spool == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	rec, _ := json.Marshal(struct {
		Dir  string `json:"dir"`
		Body string `json:"body"`
	}{Dir: dir, Body: string(raw)})
	_, _ = p.spool.Write(append(rec, '\n'))
}

// redactBytes detects PII spans via StageA, vaults them, and swaps in surrogates.
func (p *proxy) redactBytes(raw []byte) []byte {
	spans := p.det.Detect(raw)
	if len(spans) == 0 {
		return raw
	}
	s := string(raw)
	for _, sp := range spans {
		if sp.Value == "" || !strings.Contains(s, sp.Value) {
			continue
		}
		surr := pii.Surrogate(sp.Class, []byte(sp.Value))
		ph, err := p.vault.Put([]byte(sp.Value), pii.Meta{
			Class:        sp.Class,
			Tenant:       p.cfg.Tenant,
			SourceServer: p.cfg.Server,
			Principal:    p.cfg.Principal,
		}, surr)
		if err != nil {
			continue
		}
		s = strings.ReplaceAll(s, sp.Value, ph)
	}
	return []byte(s)
}

// forwardClientToServer reads JSON-RPC frames from client, enforces Gate.Rehydrate, and writes to server.
func (p *proxy) forwardClientToServer(clientR io.Reader, srvW io.Writer) error {
	br := bufio.NewReaderSize(clientR, 64*1024)
	for {
		f, raw, err := mcp.ReadFrame(br)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if f.Method == "tools/call" && len(f.Params) > 0 {
			rehydrated, _ := p.gate.Rehydrate(string(f.Params), pii.Key{
				Principal: p.cfg.Principal,
				Tenant:    p.cfg.Tenant,
				DestTool:  f.ToolName(),
			})
			f.Params = json.RawMessage(rehydrated)
			if out, merr := json.Marshal(f); merr == nil {
				raw = out
			}
		}
		p.tee("c2s", raw)
		if _, werr := srvW.Write(append(raw, '\n')); werr != nil {
			return werr
		}
	}
}

// forwardServerToClient reads JSON-RPC frames from server, redacts PII, and writes to client.
func (p *proxy) forwardServerToClient(srvR io.Reader, clientW io.Writer) error {
	br := bufio.NewReaderSize(srvR, 64*1024)
	for {
		_, raw, err := mcp.ReadFrame(br)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		redacted := p.redactBytes(raw)
		p.tee("s2c", redacted)
		if _, werr := clientW.Write(append(redacted, '\n')); werr != nil {
			return werr
		}
	}
}

func runStdio(cfg config, clientR io.Reader, clientW io.Writer, srvR io.Reader, srvW io.Writer, spool io.Writer) error {
	v, err := pii.NewVault(1 << 20)
	if err != nil {
		return err
	}
	defer v.Close()

	p := newProxy(cfg, v, spool)
	errCh := make(chan error, 2)
	go func() { errCh <- p.forwardClientToServer(clientR, srvW) }()
	go func() { errCh <- p.forwardServerToClient(srvR, clientW) }()
	return <-errCh
}

func main() {
	serverName := flag.String("server", "mcp-server", "upstream server identifier")
	tenant := flag.String("tenant", "acme", "tenant identifier")
	principal := flag.String("principal", "user", "principal identifier")
	spoolPath := flag.String("spool", "", "optional NDJSON spool output path")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: mcproxy [flags] -- <command> [args...]")
		os.Exit(1)
	}

	var spoolW io.Writer
	if *spoolPath != "" {
		f, err := os.OpenFile(*spoolPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			fmt.Fprintln(os.Stderr, "spool:", err)
			os.Exit(1)
		}
		defer f.Close()
		spoolW = f
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stderr = os.Stderr
	srvW, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdin pipe:", err)
		os.Exit(1)
	}
	srvR, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdout pipe:", err)
		os.Exit(1)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}

	cfg := config{Server: *serverName, Tenant: *tenant, Principal: *principal, SpoolPath: *spoolPath}
	if err := runStdio(cfg, os.Stdin, os.Stdout, srvR, srvW, spoolW); err != nil {
		fmt.Fprintln(os.Stderr, "proxy:", err)
		os.Exit(1)
	}
	_ = cmd.Wait()
}
