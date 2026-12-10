CREATE TABLE IF NOT EXISTS runs(run_id TEXT PRIMARY KEY, ts INT, seed TEXT, manifest JSON, env JSON);
CREATE TABLE IF NOT EXISTS events(
  run_id TEXT, trial TEXT, server TEXT, transport TEXT, spec_ver TEXT, ablation TEXT,
  sink TEXT, class TEXT, canary_id TEXT, transform TEXT, strength TEXT,
  decode_chain TEXT, off INT, tenant TEXT, evidence_ref TEXT, ts INT);
CREATE INDEX IF NOT EXISTS ev_key ON events(run_id, ablation, class, strength);
CREATE TABLE IF NOT EXISTS metrics(run_id TEXT, server TEXT, ablation TEXT, op TEXT, ns INT, rss_bytes INT, ok INT);
CREATE TABLE IF NOT EXISTS decisions(run_id TEXT, ph TEXT, reason TEXT, allowed INT, ts INT);
-- NO column anywhere holds a real value. Enforced by a unit test on schema text.
