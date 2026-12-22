# 5. Building Blocks

This chapter zooms into Ginga-NCL across three levels:

1. **Level 1 (Containers):** the deployable processes — Engine, Player, and their external neighbours.
2. **Level 2 (Engine internals):** how the Engine separates its pure **Kernel**, its I/O **Shell**, and its **Parser**.
3. **Level 3 (Components):** the internal modules of the Kernel, Shell, and Parser, followed by the Player, Launcher, Multimodal component, norm mapping, code layout, and enforced import rules.

> **Contributor rule:** Read this chapter before adding a package, moving code across packages, or changing what crosses the Kernel/Shell boundary. Every allowed package dependency is enforced automatically by `make check` ([What may import what](#what-may-import-what)).

---

## Level 1: Containers

Ginga-NCL consists of two containers: the **Engine** and the **Player**. The MQTT broker, Launcher, and Multimodal component sit outside Ginga-NCL.

![Ginga-NCL — containers (standalone mode)](diagrams/containers.svg)

In AoP mode, the TV 3.0 Application-oriented Platform (AoP) replaces the Launcher — publishing `currentApp` and `path` on the broker and serving app bundles over HTTP. The Engine and Player run unchanged ([3. Context](03-context.md)).

---

## Level 2: The Engine

Internally, the Engine is split into three distinct subsystems:

- **Kernel (`engine/kernel`):** Pure NCL semantics. Exposes `kernel.Handle(state, input) → (newState, outputs)` with **no I/O, no wall clock, and no locks**.
- **Shell (`engine/shell`):** Owns all I/O (MQTT, HTTP, timers, Lua runtime, metrics) and runs a single event loop with one inbox, feeding the Kernel one input at a time and carrying out the returned outputs.
- **Parser (`engine/ncl/parser`):** Pure XML-to-**bound-document** pipeline that validates NCL files and resolves every `id` reference into typed pointers. Used by both the Shell (when loading app bundles or pre-checking edits) and the Kernel's Editing module (when re-validating an edited document).

![Engine — components](diagrams/engine-components.svg)

### The Kernel/Shell boundary

Every interaction between the Shell and the Kernel passes through `engine/kernel/boundary`. Each input triggers one **Reaction** — the complete chain of Event state transitions, Link evaluations, and follow-up work the Kernel computes for that input, returned together as a single batch of outputs.

#### Inputs (one at a time, stamped by the Inbox on the monotonic clock)

- **Autonomous events:** Events the Engine cannot predict on its own — Player transition reports (natural `stops`, `aborts`), playback timing (`displayBegan`, `seeked`, `resumed`, `stalled`, `playing`), viewer remote keys, or multimodal recognitions.
- **Editing commands:** Live structural or lifecycle changes to the running document (A.3.22.2), already pre-checked against the NCL element grammar by the Shell.
- **Script posts:** Presentation or attribution events posted by running NCLua scripts.
- **Display presence:** The Player's retained **Display record** (advertising that the Player is connected along with its screen dimensions) appearing or disappearing.
- **Document lifecycle:** A newly loaded bound document to present, or the active app being cleared.
- **Time:** Explicit advancement via `AdvanceTo(t)`. Because the Kernel never reads the wall clock, time only moves when the Shell advances it to an input's timestamp or a due timer.

> **Timer rule:** Every input first advances the Kernel to its own timestamp. On a tie, due timers fire before external inputs. A due timer's `now` is its scheduled due time, so timer jitter never accumulates into drift.

#### Outputs (returned as one batch per Reaction)

- **Net broker change:** Diffed against the **projection** (the document state retained on the broker) that the Kernel last published — updated node list, property values, `prepared` flags, event states/occurrences, focus flags, and Player commands. Transitions that cancel within the same Reaction are collapsed on the wire (e.g., stop-then-start becomes one start; start-then-stop emits no presentation command), while links, occurrences, and NCLua still observe every transition.
- **NCLua instructions:** A.4.5 lifecycle actions, property sets, and monitored-event notifications for running Lua scripts.
- **Common Core adapter instructions:** Instructions for external TV 3.0 receiver services outside Ginga-NCL — Sensory Effect Renderers (A.4.8.1 p.190; excluded from the browser Player's projection) and the Persistent Media Player (NBR §7.6).
- **Edit results:** `scheduled`, `applied`, or `ignored` replies to editing commands.
- **`NextDue`:** The exact timestamp when the Timer service next needs to wake the Shell loop.
- **Work record & Diagnostics:** Per-Reaction performance counters (links checked/fired, transitions, follow-ups, messages — see [Measurement](measurement.md)) plus structured **Diagnostics** (typed warnings/errors from a closed catalog with fixed severities and norm citations, never sent to the Player — see [ADR: diagnostics](../adr/diagnostics.md)).

The Shell applies each batch **in strict order**: MQTT broker publishes (waiting for all PUBACKs) → Sensory Effect & Persistent Media adapters → NCLua host → Reaction Metric.

#### Two deliberate exceptions at the boundary

1. **One synchronous query (A.4.5 assessment):** An NCL `<link>` condition can include an *assessment statement* that checks a node's property value (A.3.9), and an NCLua media can bind a property to a Lua getter function (A.4.5). When a Link evaluates such a property, the Kernel queries the NCLua host synchronously through an assessment port (500 ms upper limit) so the Link resolves inside the same Reaction. All other script communication is asynchronous.
2. **Canvas bypasses the Kernel:** NCLua canvas drawing batches and pixel/text reads (`canvas:measureText`, etc.) travel directly between the Shell's NCLua host and the Player over MQTT in script order ([ADR: nclua](../adr/nclua.md)). The Kernel only computes the canvas dimensions from the Display record when starting the script.

---

## Level 3: The Kernel

### State model

The Kernel's state is three plain-data values (no goroutines, callbacks, or I/O handles):

1. **Kept document:** The Parser's bound document plus all **document-scoped** editing commands (edits delivered over broadcast transport that modify the document specification itself, A.3.22.2).
2. **Presented document:** The kept document plus **presentation-scoped** editing commands (edits from NCLua scripts or TV 3.0 WebServices that affect only the running presentation, D.5.6). Calling `startDocument` resets it back to the kept document and starts a fresh runtime model, except the settings node's `application` group, which persists until the application is finished (A.3.5 Table A.17 p.112).
3. **Runtime model:** Live per-node runtime state — Event states, occurrence counts, **Ruled property values** (property strings parsed once against the norm's property rules when set, so readers never re-parse them), `<switch>` choices, and **Reuse groups** (`<media>` nodes sharing one playback instance via `refer` with `instance="instSame"` or `"gradSame"`, A.3.12) — alongside each module's own state struct.

Because every Kernel call (`Handle`, `AdvanceTo`, `ExpireNext`) steps a copy of the state without mutating the caller's state, rejected edits roll back cleanly and conformance tests can assert purity and determinism on every step.

### Modular composer, views, and the Reaction table

Instead of one monolithic object, the Kernel is a **composer** (`engine/kernel`) coordinating 14 focused internal modules (`engine/kernel/internal/…`):

![Kernel — modules and the Reaction table](diagrams/kernel-modules.svg)

#### How modules interact

- **Strict isolation:** Each module owns its own state slice and never imports or calls another module (enforced by `make check`). When a module needs something outside its slice to change, it returns **requests** (e.g., *"start `video1`"*), which the composer routes to the owning module.
- **Three kinds of message ([ADR: kernel-and-shell](../adr/kernel-and-shell.md)):** Every message one Kernel module sends another is a `boundary.DomainEvent` (a fact about what its module owns), a `boundary.RequestToOwner` (asking the module that owns a job to do it) or a `boundary.Answer` (the owner's reply to the asker). Each type implements exactly one of these sealed interfaces, which a `boundary` test holds. Presentation control sends through `publish`, `ask` and `answer`, so a message without its category does not build; its private steps go through `step`. Only its control holds these verbs: the node and Reuse group handles read and change their own records, and the control sends what follows.
- **Read-only views (`engine/kernel/view`):** Even though modules cannot call each other, they still need to inspect facts owned by other modules to make their own decisions. A **view** is a narrow, read-only Go interface in `engine/kernel/view` that the composer constructs over the live Kernel state and passes into a module on each call. A view exposes facts without allowing mutations or triggering another module's logic:
  - **`view.Presentation`** is what every other module reads from **Presentation control** — the presented document tree, resolved `<switch>` choices, Event states and occurrence counts, property values, and the current application clock.
  - **`view.Kernel`** is what **Presentation control** reads from the other modules — such as a media's playhead position from Content time, whether a start is being held by Display hold, whether a media is already prepared by Preparation, or a synchronous NCLua property assessment.
- **Explicit Reaction order:** The **Reaction table** (`engine/kernel/reaction.go`) maps every message to an ordered list of modules. When a module emits new requests, the composer drains them depth-first before passing the original message to the next module in the row — making [ADR: one-ordered-reaction](../adr/one-ordered-reaction.md) structural.
- **Single transition authority:** Only **Presentation control** mutates NCL's Event state machines (Table A.22: transitions between `sleeping`, `occurring`, and `paused`). Every transition records its consequences and emits a single `Transitioned` request whose Reaction-table row notifies listeners in order (`Preparation → Content time → Links → NCLua bridge → Nested documents → Remote devices → Display hold → Output → Editing → Presentation control`): Content time updates repetition state (consuming presentation or attribution repetitions and ending a node's attribution repetitions when its presentation sleeps) before Links evaluates conditions or reads `repetitions`, Editing notes that a presentation began so a presentation-scoped edit has a document to change, and Presentation control finishes by deriving parent `<context>`/`<body>` states from their children per A.4.4.
- **Action facts:** Before an instructed action moves a node or cascades to its children, Presentation control raises *Action instructed* {node, action} — for any node, media or composite, including ignored transitions on sleeping nodes and stopped or aborted Pending starts — and once a composite's cascade is done it raises *Cascade ended* {node, action}. When it decides a composite's action from its children instead (A.4.4), it raises *Action derived* {node, action}: for a paused context at the moment a child takes it out of the pause, before the child's *Transitioned*, and otherwise in the derivation step. Each listener decides what the fact means to it. Content time updates a node's own pending restart on *Action instructed* and holds, releases, or drops sleeping descendants' running `repeatDelay`s across composite pauses, resumes, derived ends, stops, and aborts. Links holds an occurring composite's Links on pause, releases them when a resume's cascade ends or a derived resume or stop ends the pause, and drops a stopped or aborted composite's half-met conditions and delays until the cascade ends (A.4.3). Interaction holds Focus from the body's instructed start until that cascade ends. A context that ends by derivation drops nothing, so its Links keep their delays.
- **Presentation instance facts & Display-hold sync:** While applying a media presentation transition — before `Applied`, so Presentation control reads a current playhead when finishing the transition ([ADR: one-ordered-reaction](../adr/one-ordered-reaction.md)) — Presentation control raises *Instance started*, *Instance paused*, *Instance resumed*, and *Instance ended*, naming the instance and member path and whether the Reuse group's shared Presentation instance changed. Content time reads the member's Main event, `explicitDur`, and descriptor from `view.Presentation` on start (through the same read path as *Property changed*) and uses its recorded facts on end. Presentation control also raises *Main event chosen* when a sleeping media selects an `<area>` as its Main event (so Content time clears any sleeping Offset-time while keeping seeks made during a Pending start) and *Instance start settled* once a released Pending start finishes presenting its starting Reuse group members (so Content time folds its display lead into the playhead). Display hold notifies Content time directly when a released Pending start reports its display position (`start-shown`) and when it holds or releases a playhead (`shown-held`, `playhead-released`), reserving a clock token before releasing so re-armed edges keep their scheduled order.
- **Property changed:** Whenever a node's property value changes (including on an NCLua media whose lasting attribution event skips a new A.22 transition), Presentation control raises *Property changed*. Content time listens for `explicitDur` changes on Presented media to re-read its presented members' facts and re-arm edges against the current playhead and paused state, and Interaction moves Focus when the settings node's `application.currentFocus` is set (A.3.5 p.114).
- **Gradual attribution facts:** A `set` with `duration` on a property whose rule reads numbers, lengths or colours is one A.22 start that stores the changing value: reads work it out at the reading Reaction's now, so only its start and end are Reactions ([ADR: gradual-attribution](../adr/gradual-attribution.md)). Presentation control raises *Gradual attribution started*, *paused*, *resumed* and *ended*; Gradual attributions keeps the due end and, when it comes, sends *End gradual attribution* back, which Presentation control applies as the attribution's `stops` with Origin Timed. A media's pause, resume and abort carry to its running changes; its stop ends them silently.
- **Lifecycle facts:** The norm gives the application and its document two lifetimes (A.3.5 p.112, A.3.22.2 p.172), and Presentation control states each moment of both. *Application started* comes when the Engine runs the app, and Settings starts the `application` group afresh. *Document started* comes on the first run and on every `startDocument`, once the document is presented and before its body starts, so the first run and a restart start the document the same way. Its listeners forget the last presentation: Links, Content time's repetitions, preparations, Pending starts, held keys and scripts, frozen frames, and Remote devices copies into the new tree. *Document stopping* comes before `stopDocument` stops any event: Editing drops the edits still waiting, Display hold drops the body's pending start, and Interaction keeps Focus still, so `application.currentFocus` survives the stop. *Document stopped* comes once every event has stopped: Output lets every frozen frame go, Content time drops the restarts it holds, and Interaction settles Focus. *Application finished* comes when the Engine clears the app, after *Document stopping* and the media's stops, and Display hold forgets the Display records and releases the renderer. Clearing the app raises no *Document stopped*, so its frames stay as the wire has them. After a restart, Focus starts on the media `application.currentFocus` names (A.3.13 p.140).
- **An added Nested document:** The Bundle loader reads the document an added NCL media embeds before the edit reaches the Kernel. Once Presentation control applied the edit, Editing raises *Nested added*: `nesteddocuments` places the document in its media's region and the composer opens its state on the displays, users and devices its parent knows. A Nested document whose media an edit removed is kept but not listed, as a restart from the kept document may bring the media back.
- **A document started in the past:** A `startDocument` whose `startTime` already went by (A.3.22.2 Table A.38) runs from that instant to the present inside its own Reaction. *Catch-up began* sets the clock back, Display hold and Preparation stop waiting for the Player, and Output holds every seal; the composer then runs each due timer in order. On *Catch-up ended*, Display hold holds each moving playhead until the Player shows it, and Output publishes one batch with what is presented now, each timed media from its present position. Media whose end only the Player knows, and NCLua scripts, do not catch up.
- **Structure revised:** Whenever an editing command or Remote devices' copies change the running tree, Presentation control raises *Structure revised* with the added and removed nodes, the added and removed Links with their owners, and whether the tree was rebound from an edited document ([ADR: editing](../adr/editing.md)). Removed Links are published before any abort so they never fire on it, and removed nodes after their aborts so every abort gets its normal reaction; removed parts stay valid only during that Reaction. Its listeners run in order (`Links → Content time → Preparation → Remote devices → NCLua bridge`): Links drops state for removed Links and subtrees, indexes added ones incrementally, and reindexes from the current tree when rebound; Content time forgets removed nodes' repetitions, member edges, and standalone playheads (keeping a Reuse group's shared playhead while other members remain); Preparation forgets removed nodes' preparation state; Remote devices reconciles edits against the running tree while ignoring its own copy additions and in-flight copy removals; and, when the tree was rebound, the NCLua bridge tells each running script which of its anchors the Links now monitor.
- **Key masters' ends, other modules' facts and the Requests that stay:** Presentation control raises *Nested document ended* when a media playing a Nested document stops or aborts, after the parent's derived action and before the transition's other consequences, and the NCLua bridge raises *Script ended* when a script's launch ends; Interaction returns key control if the one that ended held it. Display hold raises *Player left* when the last Display record goes: Preparation completes the preparations that waited on the Player's report, and Interaction forgets the keys it held. Presentation control still asks an owner for work only that owner does: Display hold for what a Pending start's START names and the code areas it carries (`note-pending-start-occurrence`, `join-pending-start-area`), Preparation to complete or release a media's preparation (`complete-preparation`, `release-preparations`, A.4.2.10 p.184), and the NCLua bridge to pass a set on to its script when no attribution transition followed (`post-script-attribution`). Display hold asks Preparation the same when a held start is released, and Preparation asks itself to release what an ended composition or a failed load held.
- **Follow-ups and seal:** Deferred in-Reaction work (such as a preparation completing immediately when no Player is connected) queues as a **follow-up** and runs once primary work finishes. At the end of the Reaction, the composer seals the batch so **Output** computes the net wire diff against the previously published broker projection.

### Kernel modules at a glance

| Module | Package | Responsibility | Norm clauses |
|---|---|---|---|
| **Presentation control** | `presentation` | Drives NCL's Event state machines (Table A.22), derives composite (`<context>`/`<body>`) states from their children, resolves `<switch>`/`<descriptorSwitch>` choices, performs acting Addressing on starts, coordinates media Reuse groups (`refer`), and owns the runtime model (Event states and Ruled property values) | Table A.22, A.3.6, A.3.10, A.3.12, A.4.2–A.4.4 |
| **Links** | `links` | Evaluates `<link>` relationships: indexes triggers, tracks conditions and partial `and`-condition latches, schedules action delays, and suspends/drops links when their enclosing composite pauses, stops, or aborts | A.3.8–A.3.9, A.4.3.4–7 |
| **Content time** | `contenttime` | Tracks each media instance's playback clock: fires timed `<area>` start/end boundaries, enforces `explicitDur`, manages presentation/attribution repetitions, and executes `currentTime` seeks | A.3.6, A.4.2.11 |
| **Gradual attributions** | `gradualattributions` | Owns the time of each running Gradual attribution (a `set` with `duration`): keeps one due end per change, moves it on pause and resume, drops it on stop or abort, and asks Presentation control to end the change when it is due ([ADR: gradual-attribution](../adr/gradual-attribution.md)) | A.3.14 pp.141–142 |
| **Preparation** | `preparation` | Manages preloading media into the Player's buffer (`prepare`), shares buffers across Reuse groups, invalidates a prepared buffer if another anchor starts, and applies timeout backstops if the Player never reports ready ([ADR: per-node-topics](../adr/per-node-topics.md)) | A.3.9 p.124, A.4.2.10 |
| **Display hold** | `displayhold` | Keeps Kernel timing aligned with what the Player actually renders: tracks Display records, delays `<body>` start until an expected Player connects, holds newly started media (*Pending starts*) until `displayBegan`, and pauses playheads across seeks, resumes, and stalls with timeout backstops ([ADR: main-player-timing](../adr/main-player-timing.md)) | A.3.9 p.127 |
| **Interaction** | `interaction` | Implements the norm's Interaction Manager: manages viewer focus navigation (`focusIndex`) and initial focus, routes remote key presses/releases and multimodal Recognitions, and maintains the Key control chain (`application.currentKeyMaster`) | A.3.13, A.3.18 |
| **Editing** | `editing` | Executes live **NCL Editing Commands** (adding, updating, or removing document elements and controlling document lifecycle at runtime from broadcast transport, NCLua, or WebServices). To apply edits atomically across document and presentation scopes, it holds the kept and presented document graphs, schedules delayed edits, re-validates via `ncl/parser`, and reports edit outcomes ([ADR: editing](../adr/editing.md)) | A.3.22.2, D.5.6, A.4.1 |
| **NCLua bridge** | `nclua` | Integrates imperative NCLua scripts (`application/x-ginga-NCLua`) with declarative NCL: tracks live script instances, emits A.4.5 lifecycle/property instructions and monitored-event notifications, runs synchronous property assessments for Links, and translates script-posted events into Kernel actions ([ADR: nclua](../adr/nclua.md)) | A.4.5, D.5.5 |
| **Settings** | `settings` | Implements the document's Settings node (`application/x-ginga-settings`): stores environment and formatter-managed `application.*` properties (available even without a declared settings node) and serves snapshots to Links and NCLua scripts | A.3.5 |
| **Output** | `output` | Translates Kernel state into the minimal MQTT batch per Reaction: resolves final region geometry, tracks `freeze` last-frames (A.3.11), collapses cancelling actions, and diffs against the last published wire projection | — |
| **Nested documents** | `nesteddocuments` | Embeds a full NCL document as a `<media type="application/x-ginga-NCL">` node: bridges the parent media's anchors/properties to the child's body ports, places child regions inside the parent's region, and prefixes child wire paths ([ADR: nested-ncl-documents](../adr/nested-ncl-documents.md)) | A.3.5 p.112 |
| **Remote devices** | `remotedevices` | Replicates nodes placed on a device class once per available remote device that presents their type, from the RDM's device lists; copies nothing with no RDM | A.3.10, A.3.20.4 |
| **Context Manager** | `contextmanager` | *(Designed around)* Tracks viewer profiles for user-adapted rules across devices; stand-in reports one anonymous user | A.3.20 p.152, A.3.17, A.3.20.5 |

#### Two cross-module mechanics worth knowing

- **Addressing (A.3.6):** In NCL, a `<link>`, editing command, or script often targets a composite node (`<context>` or `<switch>`) through one of its `<port>` or `<switchPort>` interfaces rather than naming a leaf `<media>` directly. **Addressing** is the walk that follows those port mappings down to the concrete target node and anchor. Rather than living in its own Kernel module, the walk is shared pure logic in `ncl/document` exposed read-only through `kernel/view`.
  - *Why addresses stay unresolved until execution:* A `<switch>` picks one of its alternative child nodes using `<ruleBase>` test rules when it starts, and per A.3.10 that choice stays **frozen** (locked to the chosen branch) until the `<switch>` finishes presenting. Consider a `<link>` with sequential actions (`<compoundAction operator="seq">`): the first action can set a settings variable or start a `<switch>` — evaluating its rules and locking in which child is active — and the second action can target an interface exposed through that same `<switch>`'s `<switchPort>`. Because Kernel requests carry an unresolved **Address** (node path + interface name) until the moment they execute, the second action resolves *after* the first has run and sees the newly chosen branch.
  - *Read vs. act:* Every module can follow addresses through `kernel/view` to read already-chosen branches without side effects. Only **Presentation control** performs *acting* addressing, which actually evaluates and freezes a `<switch>` choice when starting it.
- **Nested documents (A.3.5 p.112):** An NCL document can embed another full NCL document as a `<media type="application/x-ginga-NCL">` node, with its own ids, settings node, focus, and key control. Each embedded document keeps a complete `kernel.State` inside `kernel.State.children`, stepped by the composer (because Kernel modules cannot import `kernel`). That design lets every other Kernel module run on a nested document identically with no nesting-depth special cases: `nesteddocuments` maps the parent/child boundary, while the composer steps the child synchronously inside the parent's Reaction, prefixes its wire paths, merges its fonts into `doc/head`, and folds its `NextDue` into the parent's.

<details>
<summary><strong>Generated Reaction table (full message-to-module routing)</strong> — click to expand</summary>

<!-- BEGIN generated from engine/kernel/reaction.go by `scripts/docs-gen`; edit the Reaction table, not this text. -->

**Who reacts to what.** Each message (an input, a request, an Event transition) and the Kernel modules that handle it, in order, read from the Reaction table (`reactionTable` in `engine/kernel/reaction.go`). Each line gathers the messages one ordered list of modules handles, in the order of their rows. The composer runs every row and drains everything a module raises before the next module in the row hears the request. It keeps the nested rows for itself, because only it can step a child Kernel State, and holds each follow-up until the Reaction's other work is done. Presentation control applies a transition's own consequences and raises one `Transitioned` request, whose row names every listener and ends with Presentation control's derivation; each handler returns its own requests to the composer, without calling another module.

| Reacts, in order | Messages |
|---|---|
| Output | `nodes-published`, `runtime-changed`, `sealed`, `withdraw`, `preparation-command`, `preparation-discarded`, `renderer-changed`, `pending-start-instructed`, `focus-moved`, `script-instructed`, `script-published`, `settings-snapshot`, `edit-answered` |
| Display hold | `start-released`, `display-input`, `display-timing`, `application-finished`, `display-recorded`, `display-removed`, `hold-body-start`, `decide-pending-start`, `note-pending-start-occurrence`, `join-pending-start-area`, `pending-start-reported`, `pending-start-released`, `shown-awaited`, `shown-reported`, `shown-released`, `shown-dropped`, `display-elapsed` |
| Content time | `playhead-released`, `instance-started`, `instance-paused`, `instance-resumed`, `instance-ended`, `main-event-chosen`, `instance-start-settled`, `seek-content`, `content-elapsed`, `set-content-repetitions`, `start-shown`, `shown-held` |
| Composer | `cause-reached`, `nested-step`, `nested-key-step`, `nested-input`, `set-nested-property`, `nested-due`, `diagnosed`, `link-work`, `follow-up`, `follow-up-due`, `run-catch-up` |
| Presentation control | `run`, `act`, `player-input`, `reserve-work`, `advance`, `apply`, `present`, `present-member`, `start-area`, `take-start`, `settle-shown`, `derive`, `children-commanded`, `remove-node`, `drop-interface`, `nodes-removed`, `action`, `content-seek-taken`, `content-transition`, `content-outlasted`, `end-gradual-attribution`, `content-restart`, `remote-copy-add`, `remote-copy-remove`, `remote-routed`, `preparation-transition`, `preparation-buffer`, `preparation-load-failed`, `preparation-completed`, `body-start-released`, `setting-attributed`, `document-commanded`, `property-edited`, `property-checked` |
| Interaction | `key-input`, `recognition-input`, `key-pressed`, `key-released`, `recognition-arrived`, `initial-focus-awaited`, `initial-focus-settled`, `key-control-offered`, `script-ended`, `nested-document-ended`, `vet-script-edit` |
| Editing | `edit-input`, `edit-arrived`, `edit-elapsed`, `edit-settled` |
| NCLua bridge | `script-input`, `script-keyed`, `post-script-attribution`, `script-post-arrived` |
| Preparation | `preparation-input`, `act-on-preparation`, `preparation-release-asked`, `release-preparations`, `preparation-reported`, `complete-preparation`, `preparation-elapsed`, `preparation-follow-up` |
| Composer → Output | `transition-recorded` |
| Composer → Presentation control | `clear`, `applied`, `transition-done`, `key-selected` |
| Remote devices → Settings | `devices-changed` |
| Context Manager | `users-changed` |
| Preparation → Content time → Links → NCLua bridge → Nested documents → Remote devices → Display hold → Output → Editing → Presentation control | `transitioned` |
| Interaction → Settings | `settled` |
| Content time → Links → Interaction | `action-instructed`, `cascade-ended` |
| Content time → Links | `action-derived` |
| Settings | `application-started`, `setting-set` |
| Output → Content time → Interaction → NCLua bridge → Settings → Links → Preparation → Display hold → Remote devices → Nested documents → Editing → Gradual attributions | `document-started` |
| Display hold → Editing → Interaction | `document-stopping` |
| Output → Content time → Interaction | `document-stopped` |
| Links → Content time → Preparation → Remote devices → Nested documents → NCLua bridge → Gradual attributions | `structure-revised` |
| Nested documents | `nested-changed`, `nested-keyed` |
| Nested documents → Composer | `nested-added` |
| Links | `triggered`, `recognized`, `reading-link-held`, `reading-link-unheld`, `link-delayed`, `link-delay-elapsed` |
| Content time → Interaction | `property-changed` |
| Gradual attributions | `gradual-attribution-started`, `gradual-attribution-paused`, `gradual-attribution-resumed`, `gradual-attribution-ended`, `gradual-attribution-elapsed` |
| Remote devices | `remote-devices-changed`, `route-remote-action` |
| Output → Presentation control | `preparation-choice-released` |
| Presentation control → Display hold → Output → Composer | `catch-up-began` |
| Composer → Display hold → Output | `catch-up-ended` |
| Display hold → Presentation control | `pending-start-held` |
| Display hold → Preparation → Interaction → Output | `pending-start-dropped` |
| Preparation → Interaction | `player-left` |
| NCLua bridge → Presentation control | `edit-revised` |

<!-- END generated -->

</details>

---

## Level 3: The Shell

Shell components never import each other; only the top-level `shell` composer wires them together. To avoid naming confusion with the Kernel's `nclua` bridge, the Shell side is called the **NCLua host**.

| Component | Package | Responsibility |
|---|---|---|
| **Composer** | `shell` | Runs the single event loop: drains the Inbox, advances the Kernel at `NextDue`, and dispatches outputs in order. |
| **Inbox** | `shell/inbox` | Stamps every incoming input on the monotonic clock in one place and queues it for the loop. |
| **Broker adapter** | `shell/broker` | The **only** Engine package that imports `engine/wire` (topic grammar and JSON schemas). Translates MQTT messages to/from typed boundary values, publishes batches, and waits for all PUBACKs. |
| **Timer service** | `shell/timer` | Schedules a single wake-up at `NextDue` (never a periodic tick) and runs NCLua's `event.timer`. |
| **NCLua host** | `shell/nclua` | Runs one isolated `gopher-lua` state per active NCLua presentation (Annex D.3), executes A.4.5 instructions, answers synchronous property assessments, feeds script posts to the Inbox, and relays canvas traffic directly to MQTT. |
| **Bundle loader** | `shell/bundle` | Watches the broker's `currentApp`/`path` topics, fetches the Document graph (the main NCL file plus all `<importNCL>` / `<importBase>` imports) from a local folder, HTTP base URL, or in-memory test bundle, runs the Parser stages with timing stamps, and hands the bound document to the Inbox. |
| **Metrics** | `shell/metrics` | Publishes one structured Metric per Reaction and per document load when `NCL_METRICS=1` ([Measurement](measurement.md)). |
| **Edit pre-check** | `shell/edit` | Runs `syntax → grammar` on incoming edit XML fragments before they enter the Kernel Inbox, rejecting malformed XML or invalid attributes early in the Shell. |
| **Sensory Effect Renderer** | `shell/sensoryeffect` | Port to the Common Core sensory effect renderers (A.4.8.1); by default `shell/broker` publishes each instruction on `{doc}/effects` ([wire contract](wire-contract.md)). |
| **Persistent Media Player** | `shell/persistentmedia` | *(Designed around)* Stand-in for the Common Core Persistent Media Player (NBR §7.6); drops instructions. |

---

## Level 3: The Parser

The Parser transforms raw NCL XML into a typed, pointer-linked **bound document** across five stages, collecting **all** diagnostics in one pass rather than stopping at the first error.

![Parser — stages](diagrams/parser-stages.svg)

| Stage | Package | Input | What it does |
|---|---|---|---|
| **1. Syntax** | `ncl/parser/syntax` | XML text | Builds a generic syntax tree retaining element names, attributes, children, and `path:line:col` source spans. |
| **2. Grammar** | `ncl/parser/grammar` | Syntax tree | Evaluates a declarative table (one row per NCL element citing Annex A, attributes, value types, and allowed child counts) via a single walker. |
| **3. Tree rules** | `ncl/parser/treerule` | Syntax tree | Runs named structural checks (e.g., `duplicate-id`, conditional requirements like "`type` required when `src` is absent"). |
| **4. Binding** | `ncl/parser/bind` | Syntax tree | Resolves every `id` reference into typed Go pointers, preserving all `<switchPort>` branches (since the active branch is chosen at runtime) and binding every imported document independently. |
| **5. Bound rules** | `ncl/parser/boundrule` | Bound document | Runs semantic checks over pointers (e.g., `bind-role` checking connector roles, plus Lua syntax checks — the only Parser package that imports Lua). |

- **Profiles:** An NCL profile (declared by the document's `xmlns`, such as `MainDTVProfile`) selects the allowed subset of NCL 4.0 modules by filtering the grammar table's module column (plus optional overrides). Out-of-profile elements are still bound so downstream diagnostics stay meaningful, then reported as errors.
- **Eager imports:** The entire Document graph (including imports and nested documents) is fetched up front, with cycles detected by resolved URI.
- **Generated rule catalog:** The grammar rows and rule definitions generate [docs/ncl-rules.md](../ncl-rules.md) directly (`scripts/docs-gen`), so author documentation never drifts from the validator.

### Walkthrough: one document through every stage

Suppose `main.ncl` has three distinct mistakes (bad MIME type on line 18, duplicate id `intro` on lines 17–18, and invalid connector role `begin` on line 22):

```xml
 1 <ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
 2   <head>
 3     <regionBase>
 4       <region id="full" width="100%" height="100%"/>
 5     </regionBase>
 6     <descriptorBase>
 7       <descriptor id="dFull" region="full"/>
 8     </descriptorBase>
 9     <connectorBase>
10       <causalConnector id="onEndStart">
11         <simpleCondition role="onEnd"/>
12         <simpleAction role="start"/>
13       </causalConnector>
14     </connectorBase>
15   </head>
16   <body id="b">
17     <port id="intro" component="intro"/>
18     <media id="intro" src="intro.mp4" type="vidoe/mp4" descriptor="dFull"/>
19     <media id="question" src="question.png" descriptor="dFull"/>
20     <link xconnector="onEndStart">
21       <bind role="onEnd" component="intro"/>
22       <bind role="begin" component="question"/>
23     </link>
24   </body>
25 </ncl>
```

1. **Bundle loader** reads `main.ncl` from the Bundle location.
2. **syntax** produces the generic tree with exact positions (`type` at `18:39`).
3. **grammar** checks each row and flags `"vidoe/mp4"` as an invalid MIME type.
4. **treerule** runs `duplicate-id` and flags the second `intro` at `18:12`.
5. **bind** links `descriptor="dFull"`, `xconnector="onEndStart"`, and each `component` into typed pointers.
6. **boundrule** runs `bind-role` and flags `"begin"` as missing from `onEndStart`.

All three diagnostics are reported together, and the Kernel does not start:

```text
main.ncl:18:39: error: "vidoe/mp4" is not a MIME type [see docs/ncl-rules.md#media]
main.ncl:18:12: error: id "intro" is already used at line 17 [see docs/ncl-rules.md#duplicate-id]
main.ncl:22:13: error: role "begin" is not in connector "onEndStart" [see docs/ncl-rules.md#bind-role]
```

Once fixed, the Bundle loader delivers the bound document to the Kernel via the Inbox, emitting a loading Metric stamped between each stage.

### Walkthrough: an editing command

Live edits reuse the Parser in two places: the **Shell** runs a fast, context-free grammar pre-check, and the **Kernel's Editing module** splices the fragment into copies of the kept/presented documents and re-checks the whole document in context.

![Walkthrough — an editing command](diagrams/edit-sequence.svg)

- **Atomic rejection:** Any validation error rejects the entire edit and leaves both documents untouched. Diagnostics go to logs and Metrics, never to the Player.
- **Edit scopes:** Document-scoped edits update both kept and presented documents (surviving `startDocument` restarts). Presentation-scoped edits (from NCLua or TV 3.0 WebServices) update only the presented document and cannot call `resumeDocument`, because broadcast transport commands take priority over script/WebServices lifecycle control (A.4.1 p.178).
- **Whole-document re-check:** `kernel/internal/editing` is the only Kernel module permitted to import `ncl/parser`. Full re-checking takes ~6.6 ms at 200 media, so incremental checking is unnecessary ([Measurement §Before and after](measurement.md#before-and-after)).

---

## Designed-around seams

External TV 3.0 Common Core services sit outside standalone Ginga-NCL scope. Rather than omitting them from the architecture, the codebase defines an explicit seam for each one — backed by a minimal stand-in today so a real integration can plug in later without restructuring the Engine:

| Norm component | Seam in this codebase | Stand-in behaviour |
|---|---|---|
| **Context Manager** (A.3.20 p.152) | Kernel module `contextmanager` | Reports one anonymous user |
| **Remote Device Manager** (A.3.20.1) | Topics `{doc}/devices/{class}` and the `device` of reports ([wire contract](wire-contract.md)), read by `shell/broker`, + Kernel module `remotedevices` | No stand-in: with no RDM publishing lists, no nodes are copied |
| **TV 3.0 WebServices bridge** (C.6.4.10) | `{doc}/edit` with `"scope":"presentation"` + `{doc}/edit/result` | Only NCLua emits presentation-scoped edits today (direct WebServices node-control requests, C.6.4.9, are not yet wired) |
| **Sensory Effect Renderer** (A.4.8.1 p.190) | Shell adapter `shell/sensoryeffect`, publishing on `{doc}/effects` | No stand-in: with no renderer subscribed, instructions go unheard |
| **Persistent Media Player** (NBR §7.6) | Shell adapter `shell/persistentmedia` | Drops playback instructions |
| **Private Base Manager** (NBR §7.11) | External publisher on `{doc}/edit` | Replaced by the Launcher in standalone mode |

---

## Player

The Player (`player/`) is a **static browser application** (`index.html`, `player.js`, `debug.html`, `debug.js`) built with Node and served by stock nginx — no custom backend code, and zero imports from `engine/`.

- **Configuration priority:** optional `config.json` (mounted per deployment) → URL query string → built-in defaults.
- **Media & fonts:** Resolves media URLs against retained `aop/{service}/{app}/path` (with optional `bundle_origin` host rewriting for Docker networking). Uses the resident Noto Sans font (§10.8 p.92) plus any bundle fonts declared in `<fontBase>` (A.3.7 p.123).
- **Three roles:** renders the receiver's **Base device** (the TV's own primary screen, as opposed to Remote devices, A.3.4), acts as the Canvas renderer for NCLua scripts, and publishes a retained Display record advertising presence and screen dimensions.
- **Single wire adapter:** Only `transport` (and its MQTT-decoding Web Worker) knows MQTT or topic strings; the rest of the Player operates on domain objects, enforced by an import allowlist in `npm test`.

### Mapping norm media-player operations to the Wire Contract

| Norm Media Player API (Implementation Guide §6.1.1) | Wire Contract equivalent |
|---|---|
| `prepare` | `{"action":"start"}` on `preparationEvent/actionNotification`; Player reports completion on `eventNotification` |
| `addEvent` / `removeEvent` | Not used — Engine times all `<area>` anchors on its own playhead ([ADR: main-player-timing](../adr/main-player-timing.md)) |
| `postAction` | JSON action on `{event}/actionNotification` (e.g., `{"action":"start","from":4.2}`) |
| `notifyEventTransition` | `eventNotification` (natural ends, load failures) and `displayNotification` (frame timing) |
| `setPropertyValue` | Retained, pre-resolved JSON value on `attributionEvent/value` |
| `requestPropertyValue` / `notifyPropertyValue` | Not used — Player already holds rendered values, and NCLua assessments stay inside the Engine |

---

## Launcher

The Launcher (`platform/launcher/`, binary `ncl-launch`) is a standalone Go module that replaces the AoP and Private Base Manager during local development and E2E testing:

- **`ncl-launch serve`** hosts app bundles from `ncl-applications/` and `e2e/bundles/` (first match wins) with `no-cache` headers, serves `/apps.json`, and provides a small web UI to launch or clear apps.
- **Single launch publisher:** `POST /launch/{app}` and `POST /clear` (used by the CLI, web UI, and E2E harness) make the Launcher the sole publisher of retained `path` and `currentApp`.
- **Transport edits:** `POST /edit/{doc}` (or `ncl-launch edit <doc> <file>`) publishes editing commands to `{doc}/edit` on behalf of the Private Base Manager.
- **Zero code coupling:** Shares no Go packages with `engine/`; topic compatibility is enforced via golden test fixtures in `engine/wire/testdata`.

---

## Multimodal component

The Multimodal component (`platform/multimodal/`) is an opt-in Python service that captures viewer gestures (and stands in for voice or other modalities) and publishes unretained **Recognitions** (detected user intents such as a hand pose or spoken command, A.3.18) to `aop/{service}/multimodal/…`. It renders nothing and subscribes to nothing; interpreting recognitions against active NCL binds is the Engine's Interaction module's job.

---

## The norm's roles

How ABNT NBR 25608:2025's conceptual components (A.4.1 p.178; A.3.20.1 Figure A.6 p.152) map onto this codebase:

| Normative role | Realization in Ginga-NCL |
|---|---|
| Formatter | Engine (`engine/`) |
| NCL Parser | Parser (`engine/ncl/parser/`) |
| Media players | Browser Player (`player/`), NCLua host (`shell/nclua`), Nested documents module |
| Interaction Manager | Interaction Kernel module (`kernel/internal/interaction`) |
| Context Manager | Context Manager Kernel module *(designed around: anonymous user)* |
| Remote Device Manager | External, over `{doc}/devices/{class}` + `kernel/internal/remotedevices` |
| Profile Manager | External AoP service *(designed around)* |
| Private Base Manager | External AoP service *(Launcher stands in)* |
| Interaction Modules (Common Core) | Multimodal component (`platform/multimodal/`, mock) |
| Sensory Effect Renderer (Common Core) | External service via `{doc}/effects` |
| Persistent Media Player (Common Core) | External service via `shell/persistentmedia` *(designed around)* |
| Settings node | Settings Kernel module (`kernel/internal/settings`) |

---

## Verification parts

- **Conformance driver (`engine/conformance`):** Executes declarative cases from `conformance/<norm-section>/` directly against the pure Kernel (plus Bundle loader and NCLua host). On every Kernel call it automatically verifies **immutability** (original state untouched) and **determinism** (replaying on an equivalent copy yields identical state and outputs, with synchronous assessment answers replayed without hitting Lua twice).
- **Benchmarks (`engine/bench`):** Go microbenchmarks exercising the pure Kernel across synthetic document shapes at N = 10, 50, and 200.
- **Scenario harness (`e2e/`):** Drives headless Chrome against the live Docker stack, launches apps via the Launcher, and reads document state exclusively through its MQTT state adapter.
- **Watch mode (`scripts/e2e -w`):** Interactive visual replay of TV use cases alongside an on-screen remote, speed toggle (Normal 1.5 s / Fast 0.3 s), and live check log for human review.

---

## Code map

```text
engine/                     Go module ncl4/engine
  cmd/ncl-engine            Wires Shell and Kernel into the daemon
  cmd/ncl-parse             CLI parser & validator printing diagnostics
  cmd/ncl-paths             Lists a bundle's Composition paths and media types
  config/                   Configuration loading (imported only by cmd/)
  kernel/                   Facade, composer, and Reaction table
    boundary/               Typed Input, Output, Work structs (data-only leaf)
    view/                   Read-only views of documents & runtime model (data-only leaf)
    internal/               One package per Kernel module (13 modules)
  shell/                    Event-loop composer
    inbox/ broker/ timer/ nclua/ bundle/ metrics/ edit/ sensoryeffect/ persistentmedia/
  ncl/
    document/               Bound-document types & Addressing walk
    propertyrule/           Property value rules & defaults (leaf)
    diagnostic/             Diagnostic struct & Code catalog (data-only leaf)
    parser/                 Pipeline facade & stage packages
      syntax/ grammar/ treerule/ bind/ boundrule/
  wire/                     Topic grammar, JSON payloads, golden files
  conformance/              Conformance test driver
  bench/                    Kernel benchmark suite, Baseline & run outputs
  structure/                Import allowlist rules & architecture test
player/                     Static browser Player (Node build → nginx)
platform/                   Local stand-ins for the TV 3.0 receiver platform
  launcher/                 Go module ncl4/launcher (ncl-launch)
  multimodal/               Python gesture recognition component
  broker/                   Mosquitto configuration
conformance/                Declarative conformance cases by norm section
e2e/                        End-to-end Scenario harness & test bundles
ncl-applications/           Sample NCL 4.0 applications
```

---

## What may import what

<!-- BEGIN generated from engine/structure/rules.go by `scripts/docs-gen`; edit the rules table, not this text. -->

The rules table (`engine/structure/rules.go`) is an import allowlist enforced by `make check` via `go list` to prevent structural drift as the codebase grows. Every new package or cross-package import fails until a row allows it.

![Allowed imports between package groups](diagrams/imports-level1.svg)

- **Purity.** Kernel and Parser packages may not import `os`, `net`, `io/fs`, `sync`, `log` or any package under them, nor the MQTT client or Lua unless their row lists it (only `ncl/parser/boundrule` lists Lua). They may use `time` for its types, but never call `time.Now`, `time.Since`, `time.Sleep`, `time.NewTimer`, `time.After`, `time.Tick`. Only `kernel` may import `runtime/trace`, to wrap each module call in a region.
- **Shared Kernel packages.** `kernel/boundary`, `kernel/view` import only `ncl/document`, `ncl/diagnostic`, `kernel/boundary`, `ncl/propertyrule` and the standard library. They hold no function that isn't a method on their own types.
- **Data-only leaves.** `ncl/diagnostic` imports only the standard library, and holds no function that isn't a method on its own types.
- **Kernel modules** never import each other. The composer may not import `ncl/document`, so it cannot make an NCL decision.
- **Shell parts** never import each other: only the Shell's composer wires them.
- **Parser stages** each import only the representation they consume, never another stage.
- **Only the Broker adapter** knows the wire: `wire` is imported only by `shell/broker`.
- **Tests are black-box.** Every test file in a Kernel, Shell or Parser package is `package x_test`. A package's tests may import what its row allows, and the package itself.
- **Across modules.** `platform/launcher/` imports nothing from `engine/`.

<details>
<summary><strong>Full package allowlist (47 packages)</strong> — click to expand</summary>

| Package | Group | May import |
|---|---|---|
| `cmd/ncl-engine` | cmd/ | `shell/broker`, `github.com/redis/go-redis/v9`, `shell`, `kernel`, `ncl/parser`, `ncl/document`, `ncl/diagnostic`, `config` |
| `cmd/ncl-parse` | cmd/ | `shell/bundle`, `shell`, `kernel`, `ncl/parser`, `ncl/document`, `ncl/diagnostic`, `config` |
| `cmd/ncl-paths` | cmd/ | `shell/bundle`, `shell`, `kernel`, `ncl/parser`, `ncl/document`, `ncl/diagnostic`, `config` |
| `shell/inbox` | Shell | `kernel/boundary` |
| `shell/broker` | Shell | `kernel/boundary`, `wire`, `github.com/eclipse/paho.mqtt.golang` |
| `shell/timer` | Shell | `kernel/boundary` |
| `shell/nclua` | Shell | `kernel/boundary`, `github.com/yuin/gopher-lua` |
| `shell/bundle` | Shell | `kernel/boundary`, `ncl/parser`, `ncl/document`, `ncl/diagnostic` |
| `shell/metrics` | Shell | `kernel/boundary`, `ncl/diagnostic` |
| `shell/edit` | Shell | `kernel/boundary`, `ncl/parser`, `ncl/diagnostic` |
| `shell/sensoryeffect` | Shell | `kernel/boundary` |
| `shell/persistentmedia` | Shell | `kernel/boundary` |
| `shell` | Shell | `kernel`, `kernel/boundary`, `ncl/diagnostic`, `shell/inbox`, `shell/broker`, `shell/timer`, `shell/nclua`, `shell/bundle`, `shell/metrics`, `shell/edit`, `shell/sensoryeffect`, `shell/persistentmedia` |
| `kernel` | Kernel | `kernel/boundary`, `kernel/view`, `runtime/trace`, `kernel/internal/presentation`, `kernel/internal/links`, `kernel/internal/contenttime`, `kernel/internal/preparation`, `kernel/internal/displayhold`, `kernel/internal/interaction`, `kernel/internal/editing`, `kernel/internal/nclua`, `kernel/internal/settings`, `kernel/internal/output`, `kernel/internal/nesteddocuments`, `kernel/internal/remotedevices`, `kernel/internal/contextmanager`, `kernel/internal/gradualattributions` |
| `kernel/boundary` (data only) | Kernel | `ncl/document`, `ncl/diagnostic` |
| `kernel/view` (data only) | Kernel | `ncl/document`, `kernel/boundary`, `ncl/propertyrule` |
| `kernel/internal/presentation` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic`, `ncl/propertyrule` |
| `kernel/internal/links` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/contenttime` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/preparation` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/displayhold` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/interaction` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/editing` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic`, `ncl/parser` |
| `kernel/internal/nclua` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/settings` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/output` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic`, `ncl/propertyrule` |
| `kernel/internal/nesteddocuments` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/remotedevices` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/contextmanager` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `kernel/internal/gradualattributions` | Kernel | `kernel/boundary`, `kernel/view`, `ncl/document`, `ncl/diagnostic` |
| `ncl/parser` | Parser | `ncl/parser/syntax`, `ncl/parser/grammar`, `ncl/parser/treerule`, `ncl/parser/bind`, `ncl/parser/boundrule`, `ncl/document`, `ncl/diagnostic` |
| `ncl/parser/syntax` | Parser | `ncl/diagnostic` |
| `ncl/parser/grammar` | Parser | `ncl/parser/syntax`, `ncl/diagnostic` |
| `ncl/parser/treerule` | Parser | `ncl/parser/syntax`, `ncl/diagnostic` |
| `ncl/parser/bind` | Parser | `ncl/parser/syntax`, `ncl/document`, `ncl/diagnostic` |
| `ncl/parser/boundrule` | Parser | `ncl/document`, `ncl/propertyrule`, `github.com/yuin/gopher-lua`, `ncl/diagnostic` |
| `ncl/document` | ncl/document |  |
| `ncl/propertyrule` | ncl/document |  |
| `ncl/diagnostic` (data only) | ncl/diagnostic |  |
| `wire` | wire |  |
| `config` | config | `config/env`, `github.com/goccy/go-yaml` |
| `config/env` | config |  |
| `conformance` | verification | `kernel`, `kernel/boundary`, `ncl/diagnostic`, `shell/bundle`, `shell` |
| `bench` | verification | `conformance`, `kernel`, `kernel/boundary` |
| `structure` | verification |  |
| `launcher/cmd/ncl-launch` | other modules | `launcher/server`, `github.com/eclipse/paho.mqtt.golang` |
| `launcher/server` | other modules |  |

</details>

<!-- END generated -->
