package store

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"io"
	"sync"
)

//go:embed schema.sql
var SchemaSQL string

// NDJSONStore appends events as newline-delimited JSON to an io.Writer.
type NDJSONStore struct {
	mu  sync.Mutex
	enc *json.Encoder
}

// NewNDJSONStore wraps w for thread-safe NDJSON event emission.
func NewNDJSONStore(w io.Writer) *NDJSONStore {
	return &NDJSONStore{enc: json.NewEncoder(w)}
}

// Emit writes a single Event as one JSON line.
func (s *NDJSONStore) Emit(ev Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enc.Encode(ev)
}

// ReadNDJSON decodes all Events from an NDJSON stream.
func ReadNDJSON(r io.Reader) ([]Event, error) {
	var out []Event
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var ev Event
		if err := json.Unmarshal(line, &ev); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, sc.Err()
}
