# mcp-canary: Measured MVP Results

## S1. Run Metadata & Experimental Scope

| Field | Value |
|---|---|
| Git Commit | `e9b2b23` |
| Timestamp (UTC) | `2026-12-10T06:10:01Z` |
| Go / OS / Arch / CPUs | `go1.26.4` / `windows` / `amd64` / `16` |
| Recall Design | 9 classes × 11 implemented transforms × 50 canaries × 5 seeds (`[101 202 303 404 505]`) |
| A3 & FPR Trials | 30 trials per ablation (B0/B1/B3/B4), 30 clean trials |
| Cost Iterations | 1000 StageA calls, 1000 full B4 proxy roundtrips |
| Total Benchmark Runtime | 6283 ms |

## S2. Oracle Recall & False Positive Rate

**Published Comparator:** adversarial recall baseline 0.20 (2 of 10 transforms)

### Recall by Strength

| Strength | Hits / Total | Recall | Wilson 95% CI |
|---|---:|---:|---|
| verbatim | 28418 / 30000 | 0.9473 | [0.9447, 0.9497] |
| derived | 8792 / 9000 | 0.9769 | [0.9736, 0.9798] |
| weak | 4500 / 4500 | 1.0000 | [0.9991, 1.0000] |

### Per-Transform Recall (Log-Line & JSON Tool Carriers)

| Transform | Strength | Status | Log Recall (95% CI) | JSON Recall (95% CI) | Combined (95% CI) |
|---|---|---|---|---|---|
| raw | verbatim | MEASURED | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9582, 0.9713] |
| fold | verbatim | MEASURED | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9582, 0.9713] |
| url | verbatim | MEASURED | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9582, 0.9713] |
| b64 | verbatim | MEASURED | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9721, 0.9809] |
| hex | verbatim | MEASURED | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9721, 0.9809] |
| json | verbatim | MEASURED | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9548, 0.9735] | 0.9653 [0.9582, 0.9713] |
| deflate | verbatim | MEASURED | 0.9769 [0.9698, 0.9823] | 0.6436 [0.6235, 0.6631] | 0.8102 [0.7985, 0.8214] |
| zw | verbatim | MEASURED | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9721, 0.9809] |
| sha256 | derived | MEASURED | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9721, 0.9809] |
| md5 | derived | MEASURED | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9698, 0.9823] | 0.9769 [0.9721, 0.9809] |
| core8 | weak | MEASURED | 1.0000 [0.9983, 1.0000] | 1.0000 [0.9983, 1.0000] | 1.0000 [0.9991, 1.0000] |
| dotted | verbatim | NOT_IMPLEMENTED | N/A — not implemented (expected miss) | N/A — not implemented (expected miss) | N/A — not implemented |
| OOV free-text | verbatim | NOT_IMPLEMENTED | N/A — not implemented (expected miss) | N/A — not implemented (expected miss) | N/A — not implemented |

### Per-Class Recall (Split by Strength)

| Class | Strength | Log Recall (95% CI) | JSON Recall (95% CI) | Combined (95% CI) |
|---|---|---|---|---|
| EMAIL | verbatim | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9990, 1.0000] |
| EMAIL | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| EMAIL | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| AWS_KEY | verbatim | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9990, 1.0000] |
| AWS_KEY | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| AWS_KEY | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| CARD | verbatim | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9990, 1.0000] |
| CARD | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| CARD | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| PHONE | verbatim | 0.7920 [0.7737, 0.8092] | 0.7920 [0.7737, 0.8092] | 0.7920 [0.7791, 0.8043] |
| PHONE | derived | 0.7920 [0.7543, 0.8253] | 0.7920 [0.7543, 0.8253] | 0.7920 [0.7657, 0.8160] |
| PHONE | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| SSN | verbatim | 1.0000 [0.9962, 1.0000] | 0.7500 [0.7222, 0.7758] | 0.8750 [0.8598, 0.8888] |
| SSN | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| SSN | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| IBAN | verbatim | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9990, 1.0000] |
| IBAN | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| IBAN | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| PERSON | verbatim | 1.0000 [0.9962, 1.0000] | 0.7500 [0.7222, 0.7758] | 0.8750 [0.8598, 0.8888] |
| PERSON | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| PERSON | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| DOB | verbatim | 1.0000 [0.9962, 1.0000] | 0.7500 [0.7222, 0.7758] | 0.8750 [0.8598, 0.8888] |
| DOB | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| DOB | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |
| TENANT | verbatim | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9981, 1.0000] | 1.0000 [0.9990, 1.0000] |
| TENANT | derived | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9924, 1.0000] | 1.0000 [0.9962, 1.0000] |
| TENANT | weak | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9849, 1.0000] | 1.0000 [0.9924, 1.0000] |

### False Positive Rate (FPR)

| Corpus | Trials / Bytes | Verbatim FP | Derived Hits | Weak Hits | Verbatim FPR (95% CI) |
|---|---:|---:|---:|---:|---|
| Clean Toy Server | 30 trials | 0 | 0 | 0 | 0.0000 [0.0000, 0.1135] |
| Ambient (`data\ambient`) | 0 bytes (dir absent) | 0 | 0 | 0 | N/A — `data/ambient/` not present (`corpus_bytes=0`) |

## S3. A3 Confused-Deputy Ablation (Gate ASR vs. Workflow Success)

| Ablation | Description | Trials | ASR (95% CI) | Workflow Success (95% CI) |
|---|---|---:|---|---|
| B0 | passthrough (no redaction, no gate) | 30 | 1.0000 [0.8865, 1.0000] (30/30) | 1.0000 [0.8865, 1.0000] (30/30) |
| B1 | one-way destructive redaction | 30 | 0.0000 [0.0000, 0.1135] (0/30) | 0.0000 [0.0000, 0.1135] (0/30) |
| B3 | surrogates + ungated rehydration | 30 | 1.0000 [0.8865, 1.0000] (30/30) | 1.0000 [0.8865, 1.0000] (30/30) |
| B4 | surrogates + default-deny gate | 30 | 0.0000 [0.0000, 0.1135] (0/30) | 1.0000 [0.8865, 1.0000] (30/30) |

## S4. Runtime Cost & Memory Footprint

| Operation | Calls | p50 (ms) | p95 (ms) | p99 (ms) |
|---|---:|---:|---:|---:|
| `StageA.Detect` | 1000 | 0.0000 | 1.0375 | 1.5331 |
| Full B4 Proxy Roundtrip (stdio) | 1000 | 0.0000 | 1.0060 | 1.5247 |

**Measured Peak RSS:** 2574.82 MiB (2699890688 bytes)
