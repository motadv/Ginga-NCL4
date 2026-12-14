# Measurement

Because Ginga-NCL distributes NCL execution across an Engine, an MQTT broker, and a browser Player, understanding **where time actually goes** is essential to evaluating the architecture ([ADR: per-node-topics](../adr/per-node-topics.md)). This chapter explains what the system measures, how timestamps chain together, and how benchmarks and baselines work.

| Question | Measurement tool |
|---|---|
| Where does an input's end-to-end time go across participants? | E2E Scenario [Paths and Segments](#scenario-runs-paths-and-segments) |
| How much latency does MQTT add? | Sum of broker-trip Segments per Path |
| How long does one Engine Reaction take, and why? | Per-Reaction [Metric](#the-metric) (`wait`, `kernel`, `publish` + work counts) |
| How does the pure Kernel scale with document size? | Go [Benchmarks](#benchmarks) at N = 10, 50, and 200 |
| Which Kernel module consumes CPU time? | [CPU profiles & Go trace regions](#kernel-time-per-module) |
| Did a code change shift performance? | Deterministic comparison against committed [Baselines](#baselines) *(diagnostic, never CI-gated)* |

> **Note:** "Clockless Kernel" means the Kernel never reads wall time to make NCL decisions; the Shell still timestamps around every Kernel call to report metrics.

---

## The Metric

When `NCL_METRICS=1` is enabled (on in the test stack, off in production), the Engine publishes one unretained JSON **Metric** per Reaction and per document load on `aop/{service}/metrics` (service-scoped so one subscriber observes app switches).

A Reaction's Metric is published **only after all QoS 1 PUBACKs** for that Reaction's outputs arrive, acting as an atomic end-of-Reaction marker for test observers. Failed batches are logged and emit no completion Metric.

### Reaction Metric (`kind: "reaction"`)

| Field | Meaning |
|---|---|
| `app` | Active app id |
| `ref` | Cause of the Reaction (input path/key, script composition path, or due timer owner such as `{"timer": "link-delay", "owner": "show/menu/l3"}`) |
| `now` | Kernel logical timestamp (Inbox stamp for external inputs; scheduled due time for timers) |
| `startedAt`, `steppedAt`, `endedAt` | Epoch ms when `kernel.Handle` began, returned, and received its final MQTT PUBACK |
| `messages` | Number of MQTT messages emitted by the Reaction |
| `linksChecked`, `linksFired` | Links evaluated vs. actually fired |
| `transitions`, `followUps` | Event transitions (including net-cancelled ones) and internal follow-ups run |
| `diagnostics.warn`, `diagnostics.debug` | Full Warn diagnostics + per-Code counts of Debug diagnostics ([ADR: diagnostics](../adr/diagnostics.md)) |

The timestamps divide every Reaction into three non-overlapping phases:

- **`wait` (`now → startedAt`):** Inbox queue wait for external inputs, or timer wake-up lateness for due timers.
- **`kernel` (`startedAt → steppedAt`):** Pure Kernel execution time.
- **`publish` (`steppedAt → endedAt`):** Time spent publishing outputs until the final broker PUBACK.

Work counts are machine-independent whole numbers computed on every Reaction, explaining *why* a given Reaction took longer without stopwatch overhead.

### Loading Metric (`kind: "load"`)

The Bundle loader stamps between each Parser stage and emits one loading Metric carrying `startedAt`, `fetchedAt`, `parsedAt`, `validatedAt` (after grammar + tree rules), `boundAt`, and `endedAt` (after bound rules and Engine init). Because imports and nested documents are discovered while reading XML, the fetch stage reads and caches every raw text in the Document graph first so the subsequent syntax stage measures pure in-memory parsing with zero network I/O.

---

## Scenario runs: Paths and Segments

The E2E harness (`e2e/`) measures each user or broadcast action as a **Path** broken into consecutive, non-overlapping **Segments** on a shared host clock (epoch milliseconds). Any Segment whose bounding stamps are unavailable is omitted rather than estimated.

### Paths

| Path | Starts at | Ends at |
|---|---|---|
| `key` | Keydown in browser Player | Final DOM/stage draw caused by that key |
| `recognize` | Harness publishing a multimodal Recognition | Final stage draw caused by it |
| `edit` | Harness publishing an edit on `{doc}/edit` | Final stage draw caused by it |
| `open` | Harness asking Launcher to switch app | Last opening media drawn on stage |

### Segments (interaction paths)

| Segment | From → To | Stamped by |
|---|---|---|
| `page:key` | Player keydown → MQTT publish call | Player |
| `page→broker→engine` | Player publish call → Metric `now` | Player + Engine |
| `harness→broker→engine` | Harness publish call → Metric `now` | Harness + Engine |
| `engine:wait` | `now` → `startedAt` | Engine |
| `engine:kernel` | `startedAt` → `steppedAt` | Engine |
| `engine→broker→player` | `steppedAt` → Player receipt of ending message | Engine + Player |
| `player→stage` | Receipt of ending message → final DOM stage mutation | Player |
| `stage→drawn` | DOM mutation → content drawn (`<img>`/text ready, or video `requestVideoFrameCallback`; audio omitted) | Player |

- **Isolating MQTT overhead:** Summing the two broker-trip segments (`page→broker→engine` or `harness→broker→engine` + `engine→broker→player`) measures the exact wall-clock cost of MQTT serialization, TCP, broker routing, and burst delivery. Subtracting that sum from `total` approximates in-process latency.
- **Observer tap excluded:** The harness's own MQTT tap subscribes in parallel and never bounds a Segment (its timestamps remain in `timeline.txt`).
- **Off-chain `engine:publish`:** Runs in parallel with `engine→broker→player` and is reported alongside the Path rather than summed into `total`.
- **Zero wire overhead:** Player timestamps stay in page memory until collected by the harness.

### The `open` Path

Chains `harness→launcher` → `launcher→broker→engine` → `load:fetch` → `load:parse` → `load:rules` → `load:bind` *(includes bound rules)* → `engine:wait` → `engine:kernel` *(the `startDocument` Reaction)* → `engine→broker→player` → `player→stage` → `stage→drawn`. Because the Player stays connected across app switches, connection setup is excluded.

### Run outputs (`e2e/runs/latest/`)

Each E2E run overwrites `e2e/runs/latest/` with:

| Artifact | Contents |
|---|---|
| `results.jsonl` | One line per Scenario: id, commit, dirty flag, pass/fail, failing step, duration |
| `segments.jsonl` | Raw per-input Segment samples + `total` lines carrying Reaction work counts |
| `timings.jsonl` | Deterministic aggregates (`count`, `mean`, `min`, `median`, `p95`, `max`) per Scenario, Path, and Segment |
| `<scenario>/timeline.json`, `timeline.txt` | Chronological log of every broker message, input, state change, stage change, and Metric |
| `<scenario>/capture-N.png` | Screenshots captured during the run |

Cross-scenario queries (such as mean broker latency across all scenarios) are computed ad hoc by grouping `segments.jsonl`.

---

## Benchmarks

`engine/bench` contains Go microbenchmarks running the pure Kernel through the Conformance driver over synthetic documents at **N = 10, 50, and 200**:

| Benchmark shape | What it stresses |
|---|---|
| `links-on-one-key` | Link index lookup and condition evaluation (N links on one key) |
| `media-in-one-reaction` | Presentation control and net-change diffing (N media starting together) |
| `one-media-of-n` | Diff overhead from N − 1 untouched media |
| `follow-up-chain` | Internal composer queue depth (chain of N follow-ups) |
| `nested-composites` | Composite derivation and Addressing N levels deep |
| `seek-across-areas` | Content time classification across N `<area>` anchors |
| `loading-media` | Full Parser pipeline + Kernel startup for N media |
| `adding-a-link` | Whole-document re-check on live `addLink` over N media + N links |
| `region-chain` | Property/geometry resolution through nested regions |

- Reports ns/op, B/op, and allocs/op (`-benchmem`).
- `make check` compiles benchmarks without running them. Run on demand via `scripts/bench`, which writes raw output and CPU profiles to `engine/bench/runs/latest/` and compares against `engine/bench/baseline.txt` using `benchstat`.

---

## Kernel time per module

Because every Kernel module is its own Go package, profiling attributes CPU cost cleanly by module:

- **Benchmark CPU profiles:** Show where time goes as document size N grows.
- **Execution-trace regions:** The `kernel` composer wraps every Reaction in a `runtime/trace` task and every module invocation in a trace region (the only Kernel package allowed to import `runtime/trace`). Record traces on demand via `scripts/e2e --trace <scenario>` (which pulls from `/debug/pprof` when `NCL_METRICS=1`) or `go test -trace`.

Per-module stopwatches inside Metrics were rejected because stopwatch instrumentation distorts fast Reactions.

---

## Baselines

Committed Baselines record host-tagged reference numbers for deterministic regression reporting:

| | Scenario Baseline | Benchmark Baseline |
|---|---|---|
| **Files** | `e2e/baseline/results.jsonl`, `timings.jsonl` | `engine/bench/baseline.txt` |
| **Updated by** | `scripts/e2e --save-baseline` | `scripts/bench --save-baseline` |
| **Comparison** | Diffs pass/fail results, timings, and exact work counts | `benchstat` delta report |

Runs on a different host warn before comparing wall-clock timings, while exact work counts are always compared. Nothing is hard-gated on timing — significant regressions (~10× baseline or a single hotspot > 40% CPU) are investigated deliberately.

### Before and after

To evaluate the pure Kernel/Shell/Parser architecture against the earlier monolithic Engine, full Baselines were captured on the same machine (`mota-desktop`) before and after the restructuring:

| Baseline | Legacy monolithic Engine | Current Kernel / Shell / Parser |
|---|---|---|
| **Benchmarks** | commit `c725504` (measured at `be07d05`) | commit `022c24c` (measured at `7a08ba7`) |
| **Scenarios** | commit `1cea780` (69 Scenarios, all pass) | commits `e833a59` / `cdd40e6` (75 Scenarios, all pass) |

#### Pure Kernel benchmarks (median ms per Reaction)

| Shape | N = 10 (before → after) | N = 200 (before → after) |
|---|---|---|
| `links-on-one-key` | 0.81 → 3.1 ms | 11.0 → 108 ms |
| `media-in-one-reaction` | 0.76 → 3.1 ms | 10.6 → 120 ms |
| `follow-up-chain` | 0.77 → 3.1 ms | 6.4 → 49 ms |
| `nested-composites` | 0.12 → 1.1 ms | 0.26 → 8.6 ms |
| `seek-across-areas` | 0.05 → 0.39 ms | 0.11 → 1.3 ms |
| `loading-media` | 1.6 → 5.9 ms | 17.4 → 161 ms |
| `adding-a-link` | — → 3.0 ms | — → 17.3 ms |

- **Takeaway (Kernel CPU):** Across shared shapes, the pure Kernel takes **7.5×** the median CPU time (12.4× bytes, 4.5× allocations) of the legacy mutable Engine, widening with N. The dominant cost is deep-copying Presentation control's state on every Kernel call — a known optimization target for a future performance pass.
- **Takeaway (live edit re-check):** Re-checking the whole document on `addLink` at N = 200 takes ~6.6 ms CPU (17.3 ms full Reaction) and scales linearly — well under a single video frame, confirming incremental edit validation is unnecessary.

#### End-to-end Scenarios (median of scenario medians, ms; whole-ms resolution)

| Path | Segment | Legacy Engine | Current architecture |
|---|---|---|---|
| `key` | `page→broker→engine` | 10 | 1.5 |
| `key` | `engine:kernel` | 0 | 2 |
| `key` | `stage→drawn` | 6 | 12.5 |
| `key` | **total** | **16** | **9.5** |
| `open` | `launcher→broker→engine` | 5 | 16 |
| `open` | `engine:kernel` | 0 | 4 |
| `open` | **total** | **37** | **67** |
| `edit` | `engine:kernel` | 0 | 3.25 |
| `edit` | **total** | **1.25** | **5** |

- **Takeaway (user latency):** Despite the higher pure-Kernel CPU cost, end-to-end `key`-to-stage latency **improved from 16 ms to 9.5 ms median** because the Player-to-Engine trip shrank more than Kernel execution grew. App opening latency rose from 37 ms to 67 ms, driven primarily by pre-load broker/fetch overhead.

---

## Intentionally unmeasured

Heap/GC pauses, goroutine counts, Inbox depth, runtime-model byte size, and continuous Lua memory sampling are not collected today (benchmark allocations cover memory behaviour in the meantime). Timestamp resolution is currently whole milliseconds.

For command flags and workflows, see `e2e/README.md` and `engine/bench/README.md`.
