# Testing & Verification

The project checks correctness at four layers, from milliseconds to minutes:

| Layer | Command | Needs Docker? | What it verifies |
|---|---|---|---|
| **Fast guardrail** | `make check` | No | Go formatting/vet/unit tests, package import rules, Conformance cases, Player build & tests, Launcher tests, E2E bundle static check |
| **Conformance** | `cd engine && go test -count=1 ./conformance` | No | Pure Kernel behaviour against ABNT NBR 25608:2025 clauses (cases live in `conformance/`) |
| **End-to-end** | `make e2e` *(or `scripts/e2e`)* | Yes | Full stack (Broker + Engine + Player + Launcher) driven in Chrome via Playwright |
| **Benchmarks** | `scripts/bench` | No | Diagnostic Kernel latency & allocation profiles against `engine/bench/baseline.txt` |

---

## When to run what

- **Every edit / commit:** `make check` (also enforced by `.githooks/pre-commit` and GitHub Actions `check.yml`).
- **Changes to Player, wire, Launcher, or E2E harness:** run `make e2e ONLY=<bundle>` for each affected bundle.
- **Timing-sensitive scenarios (anchors, delays):** run `make e2e PACE=normal ONLY=<bundle>` so Fast mode does not shift timing windows.
- **Watching a scenario visually:** `make e2e WATCH=1` (or `make e2e WATCH=1 ONLY=tv-poll`).
- **Diagnosing an E2E failure:** inspect `e2e/runs/latest/<scenario>/timeline.txt`.
- **Performance investigations:** run `scripts/bench` once after the change is final; see [Measurement](../architecture/measurement.md).

## Deeper documentation

- Conformance case format: `conformance/README.md`
- E2E harness & scenario format: `e2e/README.md`
- Benchmark shapes & baselines: `engine/bench/README.md`
- Quality goals & synchronisation accuracy: [10. Quality](../architecture/10-quality.md)
