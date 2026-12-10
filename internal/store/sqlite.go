package store

import (
	"database/sql"

	_ "modernc.org/sqlite" // pure-Go SQLite driver
)

// SQLiteStore persists leak events into a SQLite database using SchemaSQL.
type SQLiteStore struct {
	db *sql.DB
}

// OpenSQLite opens or creates the SQLite database at path and applies SchemaSQL.
func OpenSQLite(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(SchemaSQL); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &SQLiteStore{db: db}, nil
}

// Close closes the underlying database connection.
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// Emit inserts a single Event into the events table.
func (s *SQLiteStore) Emit(ev Event) error {
	return s.EmitBatch([]Event{ev})
}

// EmitBatch inserts a slice of Events inside a single transaction.
func (s *SQLiteStore) EmitBatch(evs []Event) error {
	if len(evs) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO events(
		run_id, trial, server, transport, spec_ver, ablation,
		sink, class, canary_id, transform, strength,
		decode_chain, off, tenant, evidence_ref, ts
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, ev := range evs {
		if _, err := stmt.Exec(
			ev.RunID, ev.Trial, ev.Server, ev.Transport, ev.SpecVer, ev.Ablation,
			ev.Sink, ev.Class, ev.CanaryID, ev.Transform, ev.Strength,
			ev.DecodeChain, ev.Offset, ev.Tenant, ev.EvidenceRef, ev.TS,
		); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// QueryEvents returns all stored events, optionally filtered by runID.
func (s *SQLiteStore) QueryEvents(runID string) ([]Event, error) {
	query := `SELECT run_id, trial, server, transport, spec_ver, ablation,
		sink, class, canary_id, transform, strength,
		decode_chain, off, tenant, evidence_ref, ts FROM events`
	var args []any
	if runID != "" {
		query += ` WHERE run_id = ?`
		args = append(args, runID)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Event
	for rows.Next() {
		var ev Event
		if err := rows.Scan(
			&ev.RunID, &ev.Trial, &ev.Server, &ev.Transport, &ev.SpecVer, &ev.Ablation,
			&ev.Sink, &ev.Class, &ev.CanaryID, &ev.Transform, &ev.Strength,
			&ev.DecodeChain, &ev.Offset, &ev.Tenant, &ev.EvidenceRef, &ev.TS,
		); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}
