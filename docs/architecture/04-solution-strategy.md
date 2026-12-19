# 4. Solution Strategy

ABNT NBR 25608:2025 fixes the observable behaviour of an NCL 4.0 presentation engine while leaving internal software structure to implementers (A.4.1 NOTE p.178). Every major architectural choice in **Ginga-NCL** (this repository's NCL 4.0 execution engine and browser renderer for Brazilian TV 3.0) is therefore a deliberate trade-off aimed at two prioritized quality goals: **norm conformance** and **synchronisation accuracy** ([1. Overview §Quality goals](README.md#quality-goals)).

This chapter summarizes those choices across four areas — system decomposition, Engine internals, the Parser pipeline, and architectural verification — explaining **what** each choice is, **why** it was chosen, and which **Architecture Decision Records (ADRs)** and research notes back it. For the full side-by-side comparison of design alternatives weighed before building this architecture, see [synthesis.md](../research/arch/synthesis.md).

---

## 1. System-level decomposition

### Split logic and rendering across the MQTT broker

- **Choice:** The **Engine** (the Go process that interprets NCL documents) owns 100% of NCL semantics: **Event** state machines (presentation, selection, and attribution occurrences transitioning between `sleeping`, `occurring`, and `paused` per Table A.22), `<link>` evaluation, timers, viewer **Focus** (the single focusable media eligible for activation, A.3.13), media reuse, and live editing. The **Player** (a thin browser-side renderer) obeys **Commands** (presentation instructions from the Engine) and reports back only **Autonomous events** — occurrences the Engine cannot predict on its own, such as a media's natural end, a viewer's remote key press, or when video frames actually appear on screen.
- **Why:** This follows the norm's recommended separation between an NCL formatter and plug-in media players (A.4.1 p.178; PUC-Rio Ginga-NCL Implementation Guide §6.1.1 pp.46–47) while keeping participants decoupled over the **WTVDI 2025 TV 3.0 experimentation platform**'s MQTT broker (dos Santos et al., 2025). Each participant can run in its own language and process, be replaced without touching NCL semantics, and be observed live on the broker ([ginga-engines.md §6](../research/arch/ginga-engines.md#6-side-by-side), [tv30-ecosystem.md §5](../research/arch/tv30-ecosystem.md#5-what-others-built-the-wtvdi-2025-experimentation-platform)).
- **Record:** [ADR: engine-and-peripherals](../adr/engine-and-peripherals.md).

### Project the document onto per-node MQTT topics

- **Choice:** Instead of shipping the entire document state on every change, the Engine publishes a per-node **Projection** — the live document state as the wire shows it, grouped by node (`doc/nodes` for the node inventory plus per-node event states, occurrence counts, pre-resolved property values, preparation flags, Focus, and Commands). Property values are pre-resolved, typed JSON with defaults already applied so the Player needs no NCL rules or defaults of its own. On each update, the Engine publishes only the **Net change** (topics that actually changed since the last published Projection, with cancelling actions collapsed).
- **Why:** Matches the WTVDI 2025 per-node topic model so specialized subscribers, debuggers, or test probes can follow individual nodes without parsing a second vocabulary. Prototype browser measurements under 1×–8× CPU throttling confirmed that single-media updates render in ~5 ms median; moving MQTT decoding into a browser Web Worker roughly halves main-thread work and keeps rendering smooth during large document-opening bursts ([10. Quality §Synchronisation accuracy](10-quality.md#synchronisation-accuracy)).
- **Record:** [ADR: per-node-topics](../adr/per-node-topics.md), [Wire Contract](wire-contract.md).

### Keep the Player a static page, and use a Launcher in standalone mode

- **Choice:** An NCL application is packaged as an **App bundle** (a self-contained folder holding the NCL document, media files, and Lua scripts) served from a **Bundle location** (`path` URL). The Player is served as plain static files (HTML/JS, delivered by stock nginx or any static file server) with no custom backend of its own. It fetches media directly from the **Active app**'s `path` URL and relies on the device's resident font (Noto Sans, ABNT NBR 25608:2025 §10.8 p.92) plus any fonts declared in the document's `<fontBase>`. Ginga-NCL runs in two **Operating contexts**: inside the TV 3.0 **Application-oriented Platform (AoP)** (ABNT NBR 25608:2025 §6) or in standalone mode for local development and testing. In standalone mode, a separate **Launcher** (`ncl-launch`) stands in for the AoP by hosting App bundles over HTTP and publishing the retained `currentApp` and `path` topics.
- **Why:** Eliminates mode-switching code and flags from both the Engine and the Player — the exact same containers run unchanged in AoP mode and standalone mode ([3. Context](03-context.md)).
- **Record:** [ADR: tv30-app-state](../adr/tv30-app-state.md).

### Replicate remote nodes per device

- **Choice:** One Player renders the receiver's own screen — the **Base device**, where any node without a remote **Placement** is shown (A.3.4 p.108). Nodes placed on a **Remote device** class (home-network devices registered under a class via TV 3.0 WebServices, A.3.20) are replicated once per connected device in that class and published as ordinary nodes on the per-node wire (A.3.20.4 pp.160–161). Each copy's Events move solely from its own device's reports.
- **Why:** Aligns with the norm's multi-device model — presenting different nodes on different devices with coarse synchronization between them, as in the PUC-Rio FSMDA (*Framework for Support to Multi-Device Applications*) reference implementation ([ginga-engines.md §1](../research/arch/ginga-engines.md#multiple-devices)) — and fits the norm's per-device and per-user link replication rules ([multi-user-devices.md](../research/arch/multi-user-devices.md)). Because the TV 3.0 Remote Device Manager sits outside standalone delivery, its seam is the device lists it publishes on `{doc}/devices/{class}`; with no RDM there are no devices, keeping the replication architecture in place without external WebServices ([5. Building Blocks §Designed-around seams](05-building-blocks.md#designed-around-seams)).
- **Record:** [ADR: multi-device](../adr/multi-device.md).

---

## 2. Inside the Engine: pure Kernel inside an imperative Shell

The central architectural bet of Ginga-NCL is separating **pure NCL semantics** from **all I/O, clocks, and concurrency**:

![Pure Kernel state-transition model inside the imperative Shell](diagrams/strategy-kernel-model.svg)

### Separate pure NCL logic (Kernel) from all I/O (Shell)

- **Choice:** The **Kernel** (`engine/kernel`) is a pure, clockless, lock-free state-transition function: `kernel.Handle(state, input) → (newState, outputs)` (alongside `AdvanceTo` and `ExpireNext` for scheduled timers). Each call steps a copy of the state without mutating the caller's value. The **Shell** (`engine/shell`) owns all I/O — MQTT messaging, HTTP bundle fetching, wall-clock timers, Lua script execution, and **Metrics** (per-Reaction timing and work counters) — and feeds the Kernel one stamped input at a time from a single Inbox on a single goroutine.
- **Why:** Reactive interpreter families — W3C SCXML macrosteps, synchronous languages such as Esterel and Céu, Lima's Smix synchronous kernel for NCL, and TeleMídia's `ginga` 1.x reactive engine — all isolate deterministic reaction logic from I/O concurrency ([reactive-interpreters.md](../research/arch/reactive-interpreters.md#short-answer), [formal-semantics.md §5](../research/arch/formal-semantics.md#5-smix-a-synchronous-kernel-with-an-ncl-front-end-lima-2015)). That isolation eliminates data races, lets the Conformance suite run directly against the Kernel with no broker or browser, and allows every test step to assert immutability and determinism automatically.
- **Record:** [ADR: kernel-and-shell](../adr/kernel-and-shell.md).

### One ordered Reaction per input, driven by a Reaction table

- **Choice:** Every input runs to completion in a single deterministic, depth-first **Reaction** — the full chain of Event transitions, Link evaluations, follow-ups, and outputs caused by that input (no per-node goroutines or actor mailboxes). Inside the Kernel, work is divided across 13 isolated **Kernel modules** (`presentation`, `links`, `contenttime`, `preparation`, `displayhold`, `interaction`, `editing`, `nclua`, `settings`, `output`, `nesteddocuments`, `remotedevices`, `contextmanager`). Modules never import or call each other; each reads shared facts only through narrow read-only **views** (`engine/kernel/view`). Only **Presentation control** (`presentation`) mutates NCL's Table A.22 Event state machines, emitting a single `Transitioned` request. A declarative **Reaction table** (`engine/kernel/reaction.go`) lists which modules respond to every input, request, and transition, in explicit order.
- **Why:** Keeps module boundaries enforceable, makes Link evaluation and composite-derivation order transparent and auditable, and prevents circular dependencies between NCL subsystems ([5. Building Blocks §Level 3: The Kernel](05-building-blocks.md#level-3-the-kernel)).
- **Record:** [ADR: one-ordered-reaction](../adr/one-ordered-reaction.md).

### Treat time as an input, never a periodic tick

- **Choice:** The Kernel never reads a wall clock and never runs on a fixed polling tick. The Shell passes time in via `AdvanceTo(t)`, and the Kernel returns `NextDue` (the exact timestamp of the next scheduled content edge, Link delay, or timeout backstop). Media `<area>` anchors and `explicitDur` deadlines are stored as positions along a media's **Content time** (playhead) rather than wall-clock deadlines, while **Display hold** freezes playheads and holds newly started media (*Pending starts*) until the Player reports that frames actually appeared or resumed on screen (A.3.9 p.127).
- **Why:** Matches Esterel/Céu logical-time semantics ([reactive-interpreters.md §2](../research/arch/reactive-interpreters.md#2-synchronous-languages)). Pause, seek, and Display hold simply freeze or shift the playhead; due timers execute with their scheduled due time as `now`, so timer wake-up jitter never accumulates into drift over long runs.
- **Record:** [ADR: main-player-timing](../adr/main-player-timing.md).

### Three plain-data state values

- **Choice:** Kernel state is held as three plain-data values (no goroutines, callbacks, or open I/O handles):
  1. **Kept document** — the Parser's **Bound document** (the validated, pointer-linked document graph) plus **document-scoped** editing commands (broadcast-style edits that modify the document specification itself and survive restarts, A.3.22.2).
  2. **Presented document** — the Kept document plus **presentation-scoped** editing commands (edits from NCLua scripts or TV 3.0 WebServices that alter only the running presentation, D.5.6 p.386).
  3. **Runtime model** — live **Presentation instances** (each active playback's content time and **Ruled values** — property strings parsed once against the norm's property rules), Event states, occurrence counts, **Reuse groups** (`<media>` nodes sharing one playback instance via `refer`, A.3.12), and per-module bookkeeping.
- **Why:** Mirrors the **Nested Context Model (NCM)**'s separation between data objects and presentation objects ([formal-semantics.md §1](../research/arch/formal-semantics.md#1-ncm-30-core-the-reference-model)). Separating Kept from Presented documents makes document restarts (`startDocument`) trivial — resetting Presented back to Kept with a fresh Runtime model, which keeps only the settings node's `application` group (A.3.5 p.112) — and stepping a copy of plain data makes live edit rollback atomic: a rejected edit leaves the existing state values untouched.
- **Record:** [ADR: editing](../adr/editing.md), [ADR: kernel-and-shell](../adr/kernel-and-shell.md).

### Embed NCLua in the Shell, with one synchronous assessment port

- **Choice:** **NCLua** scripts (imperative Lua 5.1 objects embedded via `<media type="application/x-ginga-NCLua">`, A.4.5 pp.187–189 and Annex D) run inside the Engine's Shell in the **NCLua host** (`shell/nclua`) using `gopher-lua` — one isolated Lua state per active Presentation instance (the norm's **NCLua player**). Nearly all traffic between Kernel and scripts is asynchronous (A.4.5 instructions out after the Reaction; script `event.post` calls back into the Shell's Inbox as fresh inputs). The sole synchronous exception at the Kernel/Shell boundary is **A.4.5 property assessment** (p.188): when a Link condition evaluates an NCLua property mapped to a Lua attribute or function, the Kernel queries the NCLua host synchronously (bounded at 500 ms) so the Link finishes inside the same Reaction. Meanwhile, NCLua `canvas` drawing and rendering-dependent reads (`measureText`, `pixel`, `dump`, image loading; D.4) bypass the Kernel entirely and travel straight between the NCLua host and the Player acting as **Canvas renderer**.
- **Why:** Running Lua in a separate broker service or inside the browser Player would force a network round-trip inside Link evaluation (or require caching stale values, which A.4.5 p.188 forbids). Hosting Lua in the Shell keeps synchronous assessments fast and in-Reaction without leaking a Lua VM into the pure Kernel, while proxying `canvas` to the Player keeps rasterization and font measurement where the pixels actually live rather than shipping rendered bitmaps from the Engine.
- **Record:** [ADR: nclua](../adr/nclua.md).

### Step Nested documents inside their parent's Reaction

- **Choice:** When a `<media type="application/x-ginga-NCL">` embeds another full NCL document — a **Nested document**, with its own ids, Settings node, Focus, and Key control (A.3.5 p.112) — the Kernel composer stores a complete child `kernel.State` inside `kernel.State.children` and steps it synchronously within the parent's Reaction. On the wire, the child's nodes appear as ordinary nodes under the embedding media's path, laid out inside that media's region.
- **Why:** Earlier Ginga engines ran nested documents as separate child formatters, breaking atomicity across the parent/child boundary. Nesting `kernel.State` keeps parent-media and child-port transitions atomic inside one Reaction, lets the Shell see a single Kernel, and lets every other Kernel module run unchanged at any nesting depth.
- **Record:** [ADR: nested-ncl-documents](../adr/nested-ncl-documents.md).

---

## 3. The Parser: a staged, I/O-free pipeline

Before any document runs, the **Parser** (`engine/ncl/parser`) turns raw NCL XML into a validated, pointer-linked **Bound document** while collecting every **Diagnostic** (a typed error or warning with `path:line:col` position, severity, and norm citation) in a single pass.

![Parser — five I/O-free stages from XML text to Bound document](diagrams/parser-stages.svg)

- **Choice:** Parsing is split into five pure stages with two explicit intermediate representations: a generic syntax tree retaining exact source spans (`syntax` → `grammar` → `treerule`) and the typed pointer-linked **Bound document** (`bind` → `boundrule`). The element grammar is declarative data — one table row per NCL element citing Annex A, filtered by the document's `xmlns` profile — evaluated by a single generic walker. The Parser performs no I/O (reading documents through a Shell-supplied source covering local folders, HTTP URLs, or in-memory test bundles), recovers from errors per element to report every problem at once, and generates [docs/ncl-rules.md](../ncl-rules.md) directly from the live grammar and rule tables.
- **Why:** Draws on modern compiler front-ends (Roslyn, rustc) and declarative XML validation (XML Schema and Schematron; [front-end.md](../research/arch/front-end.md#short-answer)). Separating syntax checks from reference binding lets the Shell reuse stages 1–2 (`syntax → grammar`) to reject malformed live edit fragments before they reach the Kernel, while keeping runtime-dependent decisions — **Addressing** (following `<port>`/`<switchPort>` mappings, A.3.6), **Switch resolution** (evaluating and freezing `<switch>` choices on start, A.3.10), and per-device/per-user replication — strictly in the Kernel ([5. Building Blocks §Level 3: The Parser](05-building-blocks.md#level-3-the-parser)).
- **Record:** [ADR: parser-pipeline](../adr/parser-pipeline.md).

---

## 4. Enforcing architecture & verifying quality

### Automated architectural guardrails

Architectural boundaries are enforced continuously rather than left to code review:

- **Go import allowlist (`engine/structure`):** A Go test run during `make check` verifies every package import via `go list` against a central allowlist (`engine/structure/rules.go`). Any unauthorized dependency — such as a Kernel or Parser package importing `os`, `net`, `io/fs`, `sync`, `log`, wall-clock `time.Now`, or another Kernel module — fails the build immediately. Go's `internal/` visibility rules reinforce module isolation, `platform/launcher/` imports nothing from `engine/`, and the allowed dependency graph is auto-generated into [5. Building Blocks §What may import what](05-building-blocks.md#what-may-import-what).
- **Player module allowlist (`player/`):** `npm test` (also run by `make check`) enforces that only the Player's `transport` adapter and its MQTT-decoding Web Worker know MQTT or wire topic strings; the rest of the Player operates solely on domain objects.

### Four-layer verification pyramid

Each layer tests at the lowest cost capable of catching its class of defect:

| Layer | Runs against | What it verifies | Command |
|---|---|---|---|
| **1. Black-box unit tests** | Individual Go (`package x_test`) and JS modules | Public package contracts, edge cases, wire golden files, and import allowlists | `make check` |
| **2. Conformance suite** (`conformance/`) | Pure Kernel + Parser + NCLua host (no broker or browser) | Declarative **Conformance cases** — minimalist In-memory bundles, timed inputs, and expected norm outputs citing Annex A/D — automatically asserting immutability and determinism on every Kernel call ([conformance-testing.md](../research/arch/conformance-testing.md#short-answer)) | `make check` |
| **3. End-to-end Scenarios** (`e2e/`) | Full Docker stack + headless Chrome | **Scenarios** exercising real App bundles across Engine, broker, Player, Launcher, and Multimodal component: rendered geometry, real media playback timing, Focus highlights, NCLua canvas output, live edits, and multimodal **Recognitions** (sensed viewer gestures or voice intents, A.3.18) | `scripts/e2e` |
| **4. Watch mode** | Full Docker stack + visible Chrome window | Interactive visual replay of **TV use cases** (backed by **Integration bundles**) with **Watch instructions** (on-screen cues telling a reviewer what to see and when), speed toggle, and an on-screen remote for human review | `scripts/e2e -w` |

### How the strategy meets the quality goals

| Quality goal | Architectural mechanism | Details |
|---|---|---|
| **Norm conformance** | One isolated Kernel module per Annex A area; declarative grammar, rule, and Diagnostic tables citing Annex A; pure, deterministic Kernel verified directly by norm-driven Conformance cases on every commit. | [10. Quality §Norm conformance](10-quality.md#norm-conformance) |
| **Synchronisation accuracy** | Engine tracks authored Content time while Display hold aligns starts and resumes with the Player's actual screen timing ([ADR: main-player-timing](../adr/main-player-timing.md)); tick-free `AdvanceTo(t)` / `NextDue` scheduling prevents cumulative drift; per-node Projection with Web Worker decoding keeps bursts fast; every Reaction emits structured timing Metrics across participants on one shared clock. | [10. Quality §Synchronisation accuracy](10-quality.md#synchronisation-accuracy), [Measurement](measurement.md) |
