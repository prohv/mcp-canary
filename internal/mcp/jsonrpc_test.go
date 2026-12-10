package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"testing"
)

func TestStdioFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	frames := []*Frame{
		{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`1`),
			Method:  "tools/call",
			Params:  json.RawMessage(`{"name":"read_file","arguments":{"path":"/tmp/a"}}`),
		},
		{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`1`),
			Result:  json.RawMessage(`{"content":[{"type":"text","text":"ok"}]}`),
		},
		{
			JSONRPC: "2.0",
			Method:  "notifications/initialized",
		},
	}

	for _, f := range frames {
		if err := WriteFrame(&buf, f); err != nil {
			t.Fatalf("WriteFrame failed: %v", err)
		}
	}

	r := bufio.NewReader(&buf)
	for i, want := range frames {
		got, _, err := ReadFrame(r)
		if err != nil {
			t.Fatalf("ReadFrame[%d] failed: %v", i, err)
		}
		if got.Method != want.Method || string(got.ID) != string(want.ID) {
			t.Errorf("frame[%d] = %+v, want %+v", i, got, want)
		}
		if i == 0 && got.ToolName() != "read_file" {
			t.Errorf("ToolName() = %q, want read_file", got.ToolName())
		}
	}
	if _, _, err := ReadFrame(r); err != io.EOF {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}

func TestStdioTransportRoundtrip(t *testing.T) {
	reqR, reqW := io.Pipe()
	respR, respW := io.Pipe()

	go func() {
		defer respW.Close()
		br := bufio.NewReader(reqR)
		req, _, err := ReadFrame(br)
		if err != nil {
			return
		}
		_ = WriteFrame(respW, &Frame{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  json.RawMessage(`{"ok":true}`),
		})
	}()

	tr := NewStdioTransport(respR, reqW)
	resp, err := tr.Roundtrip(context.Background(), &Frame{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`42`),
		Method:  "ping",
	})
	if err != nil {
		t.Fatalf("Roundtrip failed: %v", err)
	}
	if string(resp.ID) != "42" || string(resp.Result) != `{"ok":true}` {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
