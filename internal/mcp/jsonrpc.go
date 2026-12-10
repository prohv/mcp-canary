package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"sync"
)

// RPCError represents a JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// Frame represents a single JSON-RPC 2.0 message over MCP stdio.
type Frame struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// Transport exchanges MCP JSON-RPC frames.
type Transport interface {
	Roundtrip(ctx context.Context, req *Frame) (*Frame, error)
}

// IsRequest reports whether the frame is a JSON-RPC request or notification.
func (f *Frame) IsRequest() bool { return f.Method != "" }

// ToolName extracts params.name for tools/call frames, or returns "".
func (f *Frame) ToolName() string {
	if f.Method != "tools/call" || len(f.Params) == 0 {
		return ""
	}
	var p struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(f.Params, &p); err != nil {
		return ""
	}
	return p.Name
}

// ReadFrame reads one newline-delimited JSON-RPC frame, skipping empty lines.
func ReadFrame(r *bufio.Reader) (*Frame, []byte, error) {
	for {
		line, err := r.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var f Frame
			if jerr := json.Unmarshal(trimmed, &f); jerr != nil {
				return nil, trimmed, jerr
			}
			return &f, trimmed, nil
		}
		if err != nil {
			return nil, nil, err
		}
	}
}

// WriteFrame writes one newline-delimited JSON-RPC frame.
func WriteFrame(w io.Writer, f *Frame) error {
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = w.Write(b)
	return err
}

// StdioTransport implements Transport over a pair of pipes/streams.
type StdioTransport struct {
	mu sync.Mutex
	r  *bufio.Reader
	w  io.Writer
}

// NewStdioTransport wraps r and w as a synchronous stdio JSON-RPC Transport.
func NewStdioTransport(r io.Reader, w io.Writer) *StdioTransport {
	return &StdioTransport{r: bufio.NewReaderSize(r, 64*1024), w: w}
}

// Roundtrip writes req and reads the matching response frame.
func (t *StdioTransport) Roundtrip(ctx context.Context, req *Frame) (*Frame, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := WriteFrame(t.w, req); err != nil {
		return nil, err
	}
	resp, _, err := ReadFrame(t.r)
	return resp, err
}
