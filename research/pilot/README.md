# Diagnostic collector feasibility prototype

This is an exploratory stdio collector, not a complete MCP privacy auditor. It observes client stdout, client stderr, and the container's `/evidence` directory. All other paths are explicitly unobserved; network is disabled. Docker attaches its own error output to the captured stderr stream, so attribution needs review. Runs are isolated with a read-only root filesystem, no network, dropped capabilities and resource limits. Only synthetic inputs should be used.

Build and validate:

```sh
docker build -t mcp-canary-pilot:local research/pilot
cd research/pilot
python -m unittest -v test_collect
```

From the project root, run the two exploratory official reference implementations:

```sh
python research/pilot/run_reference.py docs/pilot-runs/reference-new
```

The output path must not exist. Each run creates its own container and anonymous evidence volume, captures request and response bytes and hashes, then removes only that container and its anonymous volume. On timeout or failed evidence copy, relevant coverage is `unknown`. The first fixture tests cover clean, stdout, stderr, evidence-file, encoded stderr, timeout and failed-copy behavior; they do not measure overall false positives or validate arbitrary filesystem/network monitoring.

The Dockerfile pins the Node image digest and two npm package versions; transitive dependencies are not yet frozen in a checked-in lockfile. An image ID is recorded per run. This limitation must be fixed before a reproducible large study. Package source commits have not been mapped to the seed frame commits. The two reference servers are components of the same project and are not independent research subjects.

`run_reference.py` uses a fixed synthetic string for a feasibility check, not a fresh per-run value. The filesystem failure and success use different file paths; the memory failure omits a required field. These pairs do not prove equivalent processing paths. Real-study workloads, channel boundaries, independent ground truth, size limits, and sample selection remain to be designed and validated.

`Dockerfile.candidates` builds an exploratory image containing ten separately installed, version-pinned npm packages. `run_candidates.py` performs startup, tool-list and unknown-tool probes; `run_tool_calls.py` makes five additional offline single calls; `run_markdown_pair.py` runs one local-file pair; and `run_exa_repeats.py` repeats one diagnostic observation. These are not a complete ten-server paired study. The optional dependencies and install scripts are disabled and real credentials are absent, so setup-induced failures must not be generalized to production. Candidate npm lockfiles were saved with the local results but the build does not yet consume them. The Docker CLI output may be mixed into stderr. The source and results are described in `docs/ten-server-pilot-2026-12-18.md` (the project's docs directory is Git-ignored).

The stream collector caps each stream at 4 MiB; truncation or queue overflow marks stream coverage unknown. It does not monitor arbitrary paths, background processes after container exit, or network traffic. A client deadline and bounded queue prevent an endlessly noisy server from blocking a run.
