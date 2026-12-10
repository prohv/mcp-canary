package store

// Ctx carries per-run and per-trial metadata attached to emitted events.
type Ctx struct {
	RunID     string `json:"run_id"`
	Trial     string `json:"trial"`
	Server    string `json:"server"`
	Transport string `json:"transport"`
	SpecVer   string `json:"spec_ver"`
	Ablation  string `json:"ablation"`
}

// Event records a single oracle detection without ever storing the raw secret value.
type Event struct {
	Ctx
	Sink        string `json:"sink"`
	Class       string `json:"class"`
	CanaryID    string `json:"canary_id"`
	Transform   string `json:"transform"`
	Strength    string `json:"strength"`
	DecodeChain string `json:"decode_chain"`
	Offset      int64  `json:"offset"`
	Tenant      string `json:"tenant"`
	EvidenceRef string `json:"evidence_ref"`
	TS          int64  `json:"ts"`
}

// Store persists leak detection events.
type Store interface {
	Emit(Event) error
}
