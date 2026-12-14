# 8. Concepts

This chapter documents the **five cross-cutting rules** that span multiple components of Ginga-NCL. No single package owns them; every contributor touching Engine, Player, Launcher, or verification harness code must keep these invariants intact.

| Concept | Purpose & core invariant |
|---|---|
| [Origin](#origin) | Tags *who effected* every Event transition so the Engine never echoes Player or script reports back as Commands. |
| [Composition path and Address](#composition-path-and-address) | Gives every node one unambiguous hierarchical name across MQTT topics, Diagnostics, Metrics, and tests, while deferring `<port>`/`<switchPort>` resolution until an action runs. |
| [The retain rule](#the-retain-rule) | Retains durable state on MQTT so late subscribers recover current facts, and never retains instantaneous events. |
| [Concurrency and time](#concurrency-and-time) | Serializes all concurrent Shell I/O through one monotonic-clock-stamped Inbox into a pure, lock-free, clockless Kernel. |
| [Trust](#trust) | Keeps broker authentication and authorization in the TV 3.0 platform, enforces edit scopes in the Engine, and isolates untrusted author scripts inside a Lua sandbox. |

---

## Origin

In NCL 4.0, every object's behaviour is driven by **Events** — state machines for presentation, preparation, selection, and attribution, each transitioning among `sleeping`, `occurring`, and `paused` (ABNT NBR 25608:2025, Table A.22). Because the Engine and the Player communicate asynchronously over an MQTT broker ([ADR: engine-and-peripherals](../adr/engine-and-peripherals.md)), the Engine must distinguish transitions *it initiated* from transitions *a peripheral reported*. Without that distinction, a video's natural end reported by the Player would loop back as a redundant `stop` **Command** (an instruction telling the Player to act on a media object).

Whenever an Event transitions, the **Kernel** (the pure, I/O-free part of the Engine that runs NCL semantics) tags the transition with its **Origin** — who effected it ([Glossary](../reference/glossary.md)). A composite node's derived transition inherits the Origin of the child transition that caused it.

| Origin | Who effected the transition | Typical example | What reaches the Player |
|---|---|---|---|
| **Commanded** | Engine applied an NCL action | A `<link>` starts `video1` | Action on `actionNotification` plus updated `state` & `occurrences` |
| **Timed** | Content clock reached an authored edge | `explicitDur` or `<area>` `end` | Main event end: `stop` (`"freeze": true` if descriptor sets `freeze`, A.3.11); anchor edge: `state` & `occurrences` only |
| **Reported** | Player or NCLua script reported an already-happened transition | Video natural end; Lua script posts `event.post('out', ...)` | Basic media: `state` & `occurrences` only (plus `stop` with `"freeze": true` on natural end if `freeze` is set) — **never** an echoed command; NCLua script-reported Lambda stop clears its canvas slot |
| **Displayed** | Player reported its first painted frame | `displayBegan` releasing a **Pending start** (a `start` Command already sent while its Event waited in `sleeping`) | `state` & `occurrences` only (`start` was already sent) |
| **Followed** | Another member of a **Reuse group** (a `<media>` Referent and its `instSame`/`gradSame` Referrers sharing one Presentation instance, A.3.12) changed a shared property | Attribution `set` on an `instSame` sibling | That member's property value and event topics only |
| **Invalidated** | Starting a different anchor of a prepared media aborted its buffer (A.4.2.10 p.184) | Starting `video1#ch2` while `#ch1` is prepared | `prepared` set to `false` |

### How modules use Origin

- **Output** turns `Commanded` and `Timed` Lambda-anchor transitions (and `Commanded` attribution starts) into wire Commands; it suppresses echoed Commands for `Reported` basic-media transitions and `Displayed` transitions. When a non-`Commanded` presentation stop hits a descriptor with `freeze`, Output emits `stop` with `"freeze": true` so the media becomes **Frozen** (Event `sleeping`, last frame kept on screen until restarted or its parent composition ends; A.3.11).
- **Display hold** (the Kernel module that tracks Player presence and display-timing waits) converts a released Pending start into a `Displayed` transition so Output publishes `state: "occurring"` without sending a second `start` Command.
- **NCLua** (the Kernel module coordinating Lua scripts, Annex D) marks script-posted transitions as `Reported` so the Engine never echoes a script's own post back into that script as an instruction; if a script ends its own Lambda anchor, the module closes the Lua state instead of echoing `stop`/`abort`.
- **Conformance cases** (offline norm tests run directly against the Kernel without broker or Player) assert each transition's exact Origin.

> **Invariant:** **Links** (`<link>` elements that react to Event transitions and run actions, A.3.8–A.3.9) evaluate identically regardless of Origin. Origin affects only wire Commands and downstream module routing, never whether a Link fires.

---

## Composition path and Address

In NCL, an element's `id` is unique only within its immediate composition (`<body>`, `<context>`, or `<switch>`; A.3.12 p.139). Because context reuse can place two copies of the same authored id into one document, a plain `id` cannot uniquely identify a running node.

To name every node unambiguously across every subsystem, Ginga-NCL uses two closely related forms:

- **Composition path:** The slash-separated `id`s of the enclosing compositions below `<body>`, followed by the node's own `id` (e.g., `menu/icon`). A node directly inside `<body>` has its plain `id` as its Composition path; `<body>` itself is named by its `id` (a `<body>` without one cannot be named inside NCL, A.3.3 p.107).
- **Wire path:** Prepends the `<body>`'s `id` — or the `<ncl>` element's `id` when `<body>` has none (A.3.3) — as the first MQTT topic level (e.g., `show/menu/icon`). A **Nested document** (an NCL document embedded inside a `<media type="application/x-ginga-NCL">`, A.3.5 p.112) places its nodes directly beneath its embedding media's wire path (`show/subdoc/innerBody/clip`).

| Surface | How the path appears |
|---|---|
| **MQTT topics** | One topic level per composition under `{doc}`: `{doc}/show/menu/icon/presentationEvent/state` ([Wire Contract](wire-contract.md#conventions)). |
| **`{doc}/nodes`** | Each entry's `id` is its Composition path (or body `id` for `<body>`). |
| **Kernel requests** | An unresolved **Address** (Composition path + interface name), resolved at handling time ([ADR: kernel-and-shell](../adr/kernel-and-shell.md)). |
| **Diagnostics** | Execution **Diagnostics** (structured reports with a closed Code, severity, and norm citation that never reach the Player) cite the Composition path; Parser Diagnostics cite `file:line:col` ([ADR: diagnostics](../adr/diagnostics.md)). |
| **Metrics** | Timer `ref` identifies owners by Composition path (composed under the embedding media for Nested documents): `{"timer": "link-delay", "owner": "menu/l3"}`. |
| **Scenarios & CLI** | `ncl-paths` lists an **App bundle**'s (self-contained NCL application folder's) Composition paths; `scripts/e2e --check` validates **Scenario** (automated end-to-end check) state keys against them. |
| **Remote devices** | Per-device copies of nodes placed on a remote device class (A.3.20) receive their own unique path plus a `device` field in `{doc}/nodes` ([ADR: multi-device](../adr/multi-device.md)). |

### Late addressing (`Address`, not pre-resolved anchor)

In NCL, `<port>` and `<switchPort>` elements forward references through compositions and `<switch>` nodes to an **Addressed anchor** (the concrete target node and anchor, A.3.6). Inside a `seq` compound action, an earlier action may start a `<switch>` and freeze its chosen member (A.3.10), changing what a later action in the same **Reaction** (everything the Kernel runs for one input) should reach.

To preserve that order, Kernel requests carry an unresolved **Address** rather than a pre-resolved pointer. **Addressing** runs only at the moment an action is handled:

- **Presentation control** (the Kernel module that applies Table A.22 and owns `<switch>` state) performs *acting addressing* on starts, evaluating `<switch>` rules and freezing each `<switch>` choice along the path.
- All other Kernel modules resolve addresses in read-only mode through `kernel/view`, seeing whichever `<switch>` members are already frozen.
- An Address that ends at a `<port>` with no target or a `<switchPort>` with no mapping for the chosen member raises a `path-ends-nowhere` warning Diagnostic citing A.3.10 p.135 (`conformance/A.4.2/addressing/`).

> **Invariants:**
> - Never repeat a node path inside a JSON payload — the MQTT topic itself identifies the node.
> - Each participant has exactly one topic parser, verified against shared golden files in `engine/wire/testdata`.
> - NCLua canvas drawing, reads, and answers travel on the same per-node wire path as actions and reports.

---

## The retain rule

MQTT lets a publisher mark a message as *retained* so the broker stores its latest payload and delivers it immediately to future subscribers. Using retain consistently is what lets participants start in any order without handshake protocols, while preventing stale transient events from replaying when an app switches.

> **Rule:** Retain **durable state** (facts that remain true for a late subscriber). Never retain **instants** (events that happen once).

| Retained (durable state) | Not retained (instants) |
|---|---|
| `currentApp`, `path` (active **App bundle** and its **Bundle location**) | Commands (`actionNotification`) |
| `{doc}/nodes`, `{doc}/head`, `…/interfaces` (document **Projection** structure) | Player reports (`eventNotification`, `displayNotification`) |
| Event `state`, `occurrences`, and `prepared` flags | Remote-control keys and multimodal **Recognitions** (A.3.18) |
| Property `attributionEvent/value` (pre-resolved typed JSON) | Live editing commands (`{doc}/edit`) and `edit/result` |
| Node `focus` flags (**Focus** / selection highlight, A.3.13) | NCLua canvas draw batches, reads, and answers |
| Player **Display record** (screen dimensions; cleared via MQTT Last Will) | Performance **Metrics** (`aop/{service}/metrics`) |

### Consequences

- **Self-describing startup:** Late subscribers — such as the Engine starting after the **Launcher** (standalone stand-in for the TV 3.0 platform), or the E2E verification adapter subscribing mid-run — immediately receive the active app, node list, properties, and event states. *(Full mid-programme media playback catch-up for late-joining Players remains an open design question in [11. Risks & Limitations](11-risks.md#snapshot-replay-and-tune-in-mid-programme).)*
- **Presence via Last Will:** The Player's Display record stays retained while connected and is cleared automatically by the broker via its MQTT Last Will on disconnect, telling Display hold whether a Player is attached ([ADR: main-player-timing](../adr/main-player-timing.md)).
- **Explicit clearing:** Whenever durable state stops being true (for example, a node loses Focus or `currentApp` is cleared), the writer publishes an empty retained payload to remove it from the broker.
- **No stale instants:** Unretained messages (such as a gesture Recognition arriving before an app opens, or a `start` Command from a previous run) reach only live subscribers and never replay later.

> **Invariant:** Before adding any topic, classify it as durable state or an instant. Every retained topic must be self-contained (never depending on an earlier unretained message) and have one named writer responsible for clearing it.

---

## Concurrency and time

An NCL execution engine juggles concurrent I/O — MQTT packets, HTTP bundle fetches, timers, and embedded Lua scripts — yet NCL's synchronization semantics (links, composite cascades, switch freezes, content timelines) require deterministic, race-free execution. Ginga-NCL resolves this tension with a strict **pure Kernel / imperative Shell** split ([ADR: kernel-and-shell](../adr/kernel-and-shell.md), [ADR: one-ordered-reaction](../adr/one-ordered-reaction.md)):

- The **Shell** owns all concurrent I/O goroutines and funnels every arriving input through a single unbounded **Inbox**, stamping each entry once on the host's monotonic clock.
- One **Shell event loop** goroutine drains the Inbox one stamped input at a time and calls the pure, lock-free **Kernel** (`kernel.ExpireNext` for due timers, then `kernel.Handle(state, input) → (state', output)`).
- Every Kernel call steps a private copy of `kernel.State` and commits the new state when the **Reaction** completes, so rejected edits or failed operations leave prior state untouched.

![Engine concurrency model — concurrent Shell goroutines feeding one Inbox and one pure Kernel](diagrams/concepts-concurrency.svg)

### Ordering guarantees

- **Between inputs:** Handled strictly in Inbox arrival order. MQTT preserves delivery order within a single topic (MQTT 3.1.1 §4.6), and an NCLua script's `event.post` calls preserve emission order (A.4.1 p.178). Inputs arriving from independent sources have no cross-source ordering guarantee.
- **Due timers before external inputs:** Before handling an input stamped at `t`, the Shell loop (and `kernel.Handle` when invoked directly) expires every timer due at or before `t` one by one (`kernel.ExpireNext`), each as its own Reaction at its exact scheduled due instant. When multiple timers share the same due instant, ties break by scheduling order, then by fixed timer rank (`content` → `links` → `display` → `preparation` → `editing` → Nested documents); simultaneous delayed edits execute document-scoped before presentation-scoped (A.4.1 p.178).
- **Inside a Reaction:** The **Reaction table**'s row order is the sole execution order among Kernel modules ([5. Building Blocks](05-building-blocks.md)). Deferred follow-ups run once the main cascade settles, before outputs leave the Kernel. Nested documents step synchronously inside their parent's Reaction.
- **Outputs:** For each Reaction batch, the Shell closes ending canvases, publishes the **Net change** (changed Projection topics and reduced Commands) in [Wire Contract publish order](wire-contract.md#publish-order) waiting for all QoS 1 MQTT PUBACKs, then dispatches sensory-effect, persistent-media, and NCLua script instructions, logs Diagnostics, and finally publishes the Reaction **Metric**.

### Where the loop waits

The Shell event loop blocks in **only two places**:

1. **Synchronous NCLua assessment:** When a Link evaluates a function-mapped NCLua property (A.4.5 p.188), the loop queries that script's goroutine and waits up to `min(NCL_SCRIPT_DEADLINE_MS, 500 ms)` (default **500 ms**; scripts answer between event handlers). On timeout, the assessment returns no value, the Link falls back to the cached value, and the Shell logs a warning.
2. **MQTT PUBACKs:** Waiting for broker acknowledgements of the current Reaction's Net change before publishing its Metric (measured as the `publish` segment in [Measurement](measurement.md)).

Everything else is non-blocking: script instructions go to per-script queues, Lua reads `settings` from post-Reaction atomic snapshots, bundle fetching and parsing happen off-loop, and canvas drawing/reads flow between the NCLua host and Player directly through the MQTT client outside the event loop ([ADR: nclua](../adr/nclua.md)).

### Consistency across participants

There is no distributed transaction over MQTT. The Engine is authoritative; the Player reconciles each message as it arrives and is eventually consistent within a Reaction. Stale display timing reports are discarded by matching the `occurrence` counter attached to each start (`display-report-ignored` Diagnostic; [ADR: main-player-timing](../adr/main-player-timing.md)). Running multiple Players on the same service is unsupported.

### Clocks

- **Clockless Kernel:** The Kernel never reads `time.Now()`. The Inbox stamps every external input once on the monotonic clock, and every due timer runs with its exact scheduled due time as `now` so scheduling latency never accumulates into long-run drift.
- **Single-host clock assumption:** Engine, Player, and verification harness currently share one host clock and stamp wire timing in epoch milliseconds. Display hold checks `receivedAt − shownAt` on each display report: if negative or `> 1 s`, it falls back to `receivedAt` and raises a `display-clock-skew` warning Diagnostic.

> **Invariant:** Kernel packages must never spawn goroutines, acquire locks, perform I/O, or read the wall clock. `make check` (`go test ./structure`) statically enforces the ban on `os`, `net`, `io/fs`, `sync`, `log`, and wall-clock/timer calls (`time.Now`, `time.Since`, `time.Sleep`, `time.NewTimer`, `time.After`, `time.Tick`) in all Kernel and Parser packages. Any new Shell I/O source must feed the Inbox rather than calling the Kernel directly.

---

## Trust

In TV 3.0's **Application-oriented Platform (AoP)**, authentication and broker access control belong to the platform rather than individual presentation engines. **Ginga-NCL performs no authentication or broker authorization of its own**: it trusts every message delivered to its MQTT subscriptions, enforces NCL's own **Edit scope** rules (`document`-scoped edits that outlive restarts vs. `presentation`-scoped edits that affect only the running presentation; A.3.22.2, D.5.6), and confines untrusted App bundle content and NCLua scripts inside strict boundaries.

![Trust boundaries across the TV 3.0 platform, Ginga-NCL, and untrusted App bundles](diagrams/concepts-trust.svg)

| Trust boundary | What Ginga-NCL trusts | What enforces protection |
|---|---|---|
| **MQTT broker** | All subscribed topics (edits, **Autonomous events** — unpredictable Player reports, keys, Recognitions — and Display record). | Platform broker ACLs in AoP **Operating context** (broker edits default to `"scope": "document"` unless `"scope": "presentation"` is set). In standalone mode the local broker is intentionally open. |
| **TV 3.0 WebServices** | Presentation-scoped edits bridged from companion or remote devices (C.6.4.10). | WebServices `bind-token` and `accessToken` (Annex C, C.6.8). The Engine also enforces A.4.1 p.178 priority by ignoring any presentation-scoped `resumeDocument`. |
| **App bundle** | NCL XML documents and media files fetched by the Engine and Player. | The bundle loader confines all document reads and `<importNCL>`/`<importBase>` paths strictly inside the **Bundle location** (local folder or HTTP base URL); the Parser validates the entire document graph into a **Bound document** before the Kernel runs it. |
| **NCLua scripts** | Script posts entering the Inbox as inputs (always presentation-scoped for `edit` events, D.5.6). | The Lua sandbox (`engine/shell/nclua/sandbox.go`) enforces D.3.1 exclusions (removes `package.loadlib`, `string.dump` bytecode, and host `os` functions `clock`/`execute`/`exit`/`getenv`/`remove`/`rename`/`tmpname`/`setlocale`; omits `debug` and `io` completely), confines `require`/`loadfile`/`dofile` to relative paths inside the App bundle, isolates uncaught script errors to the failing node (`conformance/D.3/lua-state/`), and caps synchronous assessments at 500 ms. |
| **Player** | Public Projection, Commands, and canvas traffic only. | Engine Diagnostics and internal Lua VM state never leave the Engine over MQTT. |

Annex D network, storage, and security APIs (`tcp`, `udp`, `http`, `sms`, `dir`, `persistent`, `signature`, `digest`, `cipher`; D.5.7–D.5.18, D.7–D.14) are not currently implemented; enabling any of them requires revisiting this trust boundary.

> **Invariant:** Keep authentication and authorization out of Ginga-NCL, document access rules for any new topic in [Wire Contract](wire-contract.md), and never expose Lua libraries outside Annex D or file access outside the App bundle.
