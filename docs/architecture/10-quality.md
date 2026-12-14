# 10. Quality

Ginga-NCL prioritizes two quality attributes, in order: **norm conformance** and **synchronisation accuracy** ([1. Overview](README.md#quality-goals)). This chapter defines concrete quality scenarios for both, explains how the architecture achieves them, and summarizes how each is verified.

For exact metric definitions, segment formulas, and full benchmark tables, see [Measurement](measurement.md).

---

## Norm conformance

**Goal:** Every runtime and parser behaviour matches ABNT NBR 25608:2025 Annex A (NCL 4.0) and Annex D (NCLua). Where the norm is silent or ambiguous, our reading is pinned by an executable Conformance case citing the exact clause. Known gaps are marked `pending` in the conformance suite and tracked as open issues.

### Quality scenarios

| ID | Stimulus | Expected response | Verification |
|---|---|---|---|
| **C1** | Author loads a bundle with multiple errors (bad MIME type, duplicate id, invalid bind role) | Parser reports all errors in one pass; Kernel does not start | Single parse emits every Diagnostic with `path:line:col`, severity, and `docs/ncl-rules.md` link ([Walkthrough](05-building-blocks.md#walkthrough-one-document-through-every-stage)) |
| **C2** | A change to a Kernel module alters Link firing order | `make check` fails immediately | Conformance suite catches the regression unless the expected output is explicitly updated with rationale |
| **C3** | A known divergence is fixed | Its `pending` conformance case begins passing | The `pending` marker is removed in the same commit |
| **C4** | Norm is silent on an edge case (e.g., `bindParam` overriding `linkParam`) | Interpretation is recorded alongside its test | Conformance case cites the clause; promoted to an ADR only if it passes the four ADR tests ([9. Decisions](09-decisions.md#what-makes-a-decision-an-adr)) |
| **C5** | Document uses an element outside its declared `xmlns` profile | Element is flagged as an error | Profile filters the grammar table's module column ([Parser](05-building-blocks.md#level-3-the-parser)) |

### How the architecture supports it

- **Clear norm ownership:** Every Annex A area maps to one Kernel module ([Building Blocks](05-building-blocks.md#level-3-the-kernel)), giving each bug or norm gap a single home.
- **Norm-cited declarative rules:** Grammar rows, tree/bound rules, and Diagnostic Codes carry explicit Annex A citations and generate [docs/ncl-rules.md](../ncl-rules.md) directly.
- **Pure, deterministic Kernel:** Because the Kernel has no I/O or wall clock, the Conformance driver runs every case without a broker or browser and checks both immutability and determinism on every step.

### How it is verified

- **Conformance suite (`conformance/<norm-section>/`):** Run on every `make check`. Cases assert what the *norm* requires (not legacy workarounds), ordered from foundational features upward so prerequisite failures surface first.
- **End-to-end Scenarios (`e2e/`):** Verify behaviours requiring the real stack — rendered geometry, real video playback timing, keyboard focus highlights, NCLua canvas output, and multimodal inputs.

### Out of scope for conformance

- Implementer-chosen internal interfaces such as the [Wire Contract](wire-contract.md) (A.4.1 NOTE p.178), verified by topic golden files instead.
- Designed-around TV 3.0 Common Core components ([11. Risks & Limitations](11-risks.md#designed-around-not-delivered)).
- A mathematical proof of a formal semantics ([NCL Semantics §Toward a formal model](ncl-semantics.md#toward-a-formal-model)).

---

## Synchronisation accuracy

**Goal:** Events follow what the viewer actually sees on screen (A.3.9 p.127), and every participant's latency contribution is measurable on one clock so the distributed architecture can be evaluated rigorously.

Because the norm specifies no numeric tolerance — only that a `delay` *"shall wait for the specified time"* (A.3.9 p.133) — our operating rule is: **never early, and late only by what can be measured.**

### Quality scenarios

| ID | Stimulus | Expected response | Measure / observed budget |
|---|---|---|---|
| **S1** | Video starts with an `<area>` at 10 s whose `onBegin` starts an image | Image appears when the screen reaches 10 s of video | Area edge is timed from the Player's `displayBegan` (`currentTime`, `shownAt`), eliminating the ~250–350 ms lead from command-based timing ([ADR: main-player-timing](../adr/main-player-timing.md)) |
| **S2** | Link with a 2 s delay fires (or a chain of delays runs) | Action fires at 2 s with zero cumulative drift | Never early; late only by Timer service jitter because each timer executes at its exact due time |
| **S3** | Video stalls or viewer seeks | Content anchors pause until playback actually resumes | Display hold freezes the playhead until `playing` or `seeked` (5 s backstop for seeks/resumes) |
| **S4** | Viewer presses a key starting one media | Media appears promptly | Prototype wire load measurements: ~5 ms median (p95 < 10 ms) across 1×–8× browser CPU throttling |
| **S5** | One Reaction starts 50 media simultaneously | All 50 render cleanly | Prototype measurements: 6–7 ms at 1–2× CPU, 13–30 ms at 4–8× (1–2 frame stagger accepted on slow hardware) |
| **S6** | Document with 200 media opens | First frame renders | Prototype measurements: 7,201 initial messages drawn in 0.17 s (1× CPU) to 1.1 s (8× CPU); Web Worker MQTT decoding roughly halves main-thread cost |
| **S7** | Scenario key moves Focus | End-to-end latency breaks down cleanly by participant | Path Segments sum to total latency on a single clock ([Measurement](measurement.md#scenario-runs-paths-and-segments)) |

### How the architecture supports it

- **Screen-driven timing:** Content time tracks authored playhead positions while Display hold gates transitions on Player frame reports (`displayBegan`, `seeked`, `resumed`, `playing`).
- **Tick-free scheduling:** `AdvanceTo(t)` / `NextDue` wakes the Shell only when work is due, eliminating fixed-interval polling jitter and cumulative drift ([8. Concepts §Clocks](08-concepts.md#clocks)).
- **Lossless burst delivery:** QoS 1 publishing with `max_queued_messages 0` on Mosquitto and a Web Worker MQTT decoder in the Player keep per-node updates reliable and responsive.

### How it is verified

- **Norm-time Scenario assertions:** E2E `within` bounds measure against the Kernel's `now` rather than wall-clock lag, so machine speed shows up cleanly in latency reports without causing flaky failures.
- **Per-Reaction Metrics & Path Segments:** Every E2E run records wait/kernel/publish timings and cross-participant Segments against a committed Baseline without hard-gating CI on wall-clock speed ([Measurement](measurement.md)).
- **Kernel Benchmarks (`scripts/bench`):** Track scaling across N = 10, 50, and 200. In the current pure-Kernel architecture, per-Reaction CPU cost is higher than the legacy monolithic Engine due to deep-copying state per call (tracked for future optimization), while end-to-end key-to-stage latency improved from 16 ms to 9.5 ms median ([Measurement §Before and after](measurement.md#before-and-after)).
- **Long-run drift check (on demand):** Verifies S2 over a 10-minute chain of 10 ms delayed restarts on the wall clock, failing if any delay fires early or drifts off normative time:
  ```bash
  cd engine && NCL_DRIFT_RUN=10m go test ./shell -run TestAChainOfDelaysNeverDrifts -v -timeout 0
  ```

### Out of scope for synchronisation

- **Mid-programme Player tune-in:** A Player joining after media are already playing does not catch up until the next start or seek ([11. Risks & Limitations](11-risks.md#snapshot-replay-and-tune-in-mid-programme)).
- **Remote devices:** Multi-device synchronization is intentionally coarse (device-class model).
- **Multi-host clock skew:** Segment timings assume Engine, Player, and harness share a host clock.
