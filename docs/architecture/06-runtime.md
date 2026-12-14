# 6. Runtime

This chapter traces five realistic **TV use cases** step by step across the MQTT broker, **Engine Shell**, **Engine Kernel**, and **Player**. Each walkthrough shows how the building blocks from [5. Building Blocks](05-building-blocks.md) collaborate at runtime using the real MQTT topics defined in the [Wire Contract](wire-contract.md), grounded in **ABNT NBR 25608:2025** (Annex A for NCL 4.0, Annex C for TV 3.0 WebServices, and Annex D for NCLua).

| Use case | Key mechanisms demonstrated | Verification & implementation status |
|---|---|---|
| [Opening an app](#opening-an-app) | `currentApp` launch, bundle fetch, parsing, Preparation, `displayBegan` | Exercised by every end-to-end Scenario |
| [Cooking show](#cooking-show-gestures-voice-and-time-anchors) | Multimodal Recognitions, `currentTime` seek, Display hold | Hand-pose Recognitions built (`ncl-applications/cook`, `conformance/A.3.18/`); seek & Display hold verified in `anchor` Scenarios; `onVoiceRecognition` not yet wired |
| [Live-broadcast poll](#live-broadcast-poll-an-edit-from-the-transport) | Live document-scoped edits (`addNode`, delayed `addLink`), all-or-nothing rejection | Built (`tv-poll` Integration bundle) |
| [NCLua-driven app](#nclua-driven-app-a-script-holds-the-keys) | Key control (`application.currentKeyMaster`), canvas drawing, script posts, synchronous A.4.5 assessment | Built (`tv-shopping` Integration bundle) |
| [Multi-device quiz](#multi-device-quiz-a-question-per-phone) | Per-device node replication, per-device state, shared score total | Base-device half built; Remote-device half designed around |

### Reading the sequence diagrams

- **Topic shorthand:** `{doc}` stands for `aop/{service}/{app}/doc`, and individual node topics sit under `{doc}/{body}/…` ([Wire Contract](wire-contract.md)).
- **Focused participants:** [Opening an app](#opening-an-app) shows the **MQTT broker** explicitly to illustrate retained topics, pub/sub fan-out, and QoS 1 PUBACKs. To keep the remaining walkthroughs readable at a glance, they omit the repeated broker relay hop — every arrow between an external participant (Player, Multimodal component, Launcher/PBM, or WebServices bridge) and the Engine travels over MQTT. Likewise, the Engine is shown as one **Engine (Shell + Kernel)** lifeline except where its internal Shell/Kernel or NCLua-host boundary is central to the flow.
- **Reactions, Net change, and Metrics:** Each input entering the Engine triggers one complete **Reaction** inside the pure **Kernel** — every Event state transition, Link evaluation, and follow-up returned together as one batch. The **Shell** publishes the **Net change** (only the topics that changed since the last published **Projection** of the document's state, with cancelling Commands reduced) in [publish order](wire-contract.md#publish-order), waits for all QoS 1 MQTT PUBACKs, and then emits one **Metric** (a timing and work-counter record on `aop/{service}/metrics` when `NCL_METRICS=1`).
- **Designed-around seams:** Participants labeled *(designed around)* represent external TV 3.0 components reserved by architectural ports and stand-ins rather than implemented in this repository.

---

## Opening an app

Every TV session begins with announcing the **Active app** — the single App bundle currently running for a TV service. Whether the receiver's **Application-oriented Platform (AoP)** (in AoP mode) or the **Launcher** (its standalone stand-in) publishes `currentApp` and `path`, the Engine and Player execute the exact same startup sequence.

![Runtime sequence — opening an app](diagrams/runtime-open-app.svg)

### Key takeaways

- **Display record gates startup:** A connected Player publishes a retained **Display record** (`aop/{service}/display/{id}`) advertising its presence and screen dimensions, with an MQTT Last Will to clear it on disconnect. When the Engine runs with `NCL_PLAYER=expected`, it fetches and parses the **Document graph** (the main NCL file plus every imported document) immediately into a **Bound document** (an immutable, validated model with all `id` references resolved to typed pointers), initializes its **kept document** (original plus broadcast edits), **presented document** (live run), and runtime model, and then uses **Display hold** to pause `<body>` startup until a Display record arrives — guaranteeing a late-connecting Player never misses the opening Commands ([ADR: main-player-timing](../adr/main-player-timing.md)). In headless tests (`NCL_PLAYER=none`), starts transition directly to `occurring`.
- **Validation is part of loading:** If the Parser encounters any syntax, grammar, tree-rule, binding, or bound-rule error, the Shell logs structured **Diagnostics** (typed reports with norm citations, never sent to the Player) and leaves the previous state untouched.
- **Preparation precedes presentation:** Every media start issues a **Preparation** Command (`preparationEvent` `start`, preloading content into the Player's buffer) alongside the presentation `start` Command, which Display hold keeps as a **Pending start** (still `sleeping` in NCL). Because the Player reports preparation `stops` before `displayBegan` (when the first frame paints), the Engine marks the media **Prepared** and releases the Pending start into `occurring`, preserving the normative ordering (Annex A.4.2.10 p.184) without extra round-trips ([ADR: per-node-topics](../adr/per-node-topics.md)).
- **Hot-swapping apps:** Publishing an empty `currentApp` clears the Active app and tears down its runtime state; publishing a new app id switches documents inside the same Engine process without restarting ([ADR: tv30-app-state](../adr/tv30-app-state.md)).

---

## Cooking show: gestures, voice and time anchors

A recipe video is segmented into cooking steps using temporal `<area>` anchors (`begin`/`end`). Because the viewer's hands are busy, they navigate hands-free: pointing up jumps to the next step, an open palm pauses playback, and (in the normative NCL 4.0 model) saying *"repeat"* restarts the current step. Side panels listing each step's ingredients open and close automatically via `onBegin` and `onEnd` Links bound to those `<area>` anchors.

*Normative basis:* Annex A.3.18 pp.148–150 (`onHandPoseRecognition`, `onVoiceRecognition`), A.3.6 pp.117–119 (`<area>` `begin`/`end`), A.4.2.1 pp.179–180 & A.4.2.11 p.184 (seek via `currentTime`), A.3.9 p.127 (display-driven event start).

![Runtime sequence — cooking show gesture seek and Display hold](diagrams/runtime-cooking-show.svg)

### Key takeaways

- **Recognitions are unretained instants:** A **Multimodal component** (an external sensor service standing in for the TV 3.0 Common Core's Interaction Modules) publishes each **Recognition** — a single recognized key such as `POINTING_UP` — as an **Autonomous event** (an input the Engine cannot predict). Recognition topics are scoped to the TV service (matching per-service camera and microphone consent) and are never retained, so stale inputs never fire on a newly loaded app. Today the Engine wires `handPoseRecognitionEvent` end to end; `voiceRecognitionEvent` follows the same A.3.18 contract once a voice component is wired.
- **Engine interprets modalities:** The Multimodal component renders nothing and holds no NCL awareness — it only reports raw keys. Inside the Kernel, the **Interaction** module matches each Recognition against active Link binds; per A.3.9 p.125 and A.3.18 p.149, a bind on an `<area>` only matches while that `<area>` is `occurring` or `paused`.
- **Authored position, screen timing:** A **Seek** publishes `currentTime` as a retained `attributionEvent/value` (whereas initial playback offsets travel in the `start` Command's `"from"` field, keeping the two unambiguous). The Kernel classifies which `<area>` anchors end or begin from the authored target position (A.4.2.1, A.4.2.11), while **Display hold** freezes the Kernel's playhead until the Player reports `seeked` (or a 5 s backstop elapses) — ensuring step 3's ingredient panel appears when step 3 actually hits the screen ([ADR: main-player-timing](../adr/main-player-timing.md)).
- **Pause and stall handling:** A gesture-triggered `pause` stops the playhead immediately; a Player `stalled` display report holds playhead progress indefinitely until `playing` arrives.

---

## Live-broadcast poll: an edit from the transport

During a live talk show, the broadcaster injects an interactive poll that did not exist in the original App bundle. In AoP mode, the **Private Base Manager (PBM)** decodes broadcast DASH `<Event>` editing commands and publishes them to `{doc}/edit`; in standalone mode (and the `tv-poll` Integration bundle), the Launcher stands in for it.

*Normative basis:* Annex A.3.22.2 pp.167–175 (Table A.38), A.4.1 p.178 (transport priority on `resumeDocument`), Annex D.5.6 pp.386–387 (`edit` event class).

![Runtime sequence — live-broadcast poll injected via editing commands](diagrams/runtime-live-poll.svg)

### Key takeaways

- **Edit scope reflects authority:** Every editing command carries an **Edit scope**. Commands arriving from broadcast transport default to `document` scope — modifying both the **kept document** and the **presented document**, so the edit survives a `startDocument` restart. Commands originating from NCLua scripts or TV 3.0 WebServices are always `presentation`-scoped — updating only the live presentation and forbidden from calling `resumeDocument` when the transport paused the document (A.4.1 p.178, D.5.6).
- **Two-stage, all-or-nothing validation:** The Shell's **Edit pre-check** parses each incoming XML fragment (`xmlNode`, `xmlLink`, `xmlInterface`) through the context-free `syntax → grammar` stages before enqueueing it. Inside the Kernel, **Editing** splices the fragment into copies of the kept/presented documents and re-runs `tree rules → binding → bound rules` across the whole document. Any error rejects the entire command (`outcome: "ignored"` on `{doc}/edit/result`) without mutating the running state; Diagnostics stay in logs and Metrics.
- **Deterministic timing and priority:** Commands execute in Inbox arrival order. A command with a `time` field returns `outcome: "scheduled"` and arms `NextDue`; when the Shell's Timer service wakes at that timestamp, it calls `kernel.ExpireNext` to apply the edit. If multiple delayed edits fall due at the same instant, `document`-scoped edits run before `presentation`-scoped ones (A.4.1 p.178).
- **Invisible to the Player:** The Player never subscribes to `{doc}/edit`. When `addNode` succeeds, the new nodes simply appear in `{doc}/nodes` through the normal Projection. When `removeNode` deletes a presented node, the Kernel aborts it first (firing any `onAbort` Links), removes it from `{doc}/nodes`, and reports any dangling references as **Void** under `{doc}/edit/result`'s `voided` field ([ADR: editing](../adr/editing.md)).

---

## NCLua-driven app: a script holds the keys

This flow follows the `tv-shopping` Integration bundle — an interactive shopping overlay over a live video, driven by two imperative **NCLua** scripts (`application/x-ginga-NCLua`, Annex A.4.5 & Annex D) for a product carousel and a checkout screen:

1. **Timed offer:** A live shopping show plays full screen with `<area>` time anchors for each featured product. When `segSneakers` begins at 2 s, a *PRESS RED TO SHOP* banner appears and sets `shop.product` (mapped through a `<port>` to `carousel.product`) to `"sneakers"`; when the segment ends, the banner disappears.
2. **Opening the shop:** Pressing **RED** shrinks the video into the top-right corner (`show.bounds`, authored with a 1 s animation duration that is applied immediately today while [#307](https://github.com/motadv/NCL4/issues/307) is open), opens a category sidebar, and launches the `carousel` NCLua script, which draws its UI directly onto its canvas.
3. **Handing over Key control:** Arrow keys move Engine **Focus** (the single focusable media eligible for activation via `focusIndex`) between categories and the carousel. Pressing **ENTER** on the focused carousel triggers **Selection** and transfers **Key control** by setting `application.currentKeyMaster` to `"carousel"`. Subsequent keys route straight to Lua, which animates its highlight via `event.timer` and posts a `buy` anchor presentation event on **ENTER** (firing a Link that displays a 2 s *ADDED TO BASKET* toast).

*Normative basis:* Annex A.3.6 pp.117–119, A.3.9 pp.127–133, A.3.11 p.136, A.3.13 pp.140–141, A.3.14 pp.141–142, A.4.5 pp.187–189, Annex D (D.4 Canvas API, D.5.2–D.5.3, D.5.5).

![Runtime sequence — NCLua shopping overlay opening and Key control](diagrams/runtime-nclua-keymaster.svg)

4. **Returning Key control and synchronous assessment:** Pressing **BACK** always returns Key control to the Engine (`application.currentKeyMaster := ""`), restoring Focus to the carousel. Pressing **GREEN** evaluates a Link that synchronously queries Lua's `basketEmpty` and `total` properties — either showing an empty-basket hint or launching the `checkout` NCLua script with the computed total (`288`).
5. **Closing the shop:** Because the Engine now holds Key control, a second **BACK** triggers the closing Link — stopping the `shop` context and restoring the live show to full screen.

![Runtime sequence — returning Key control, synchronous A.4.5 assessment, and closing](diagrams/runtime-nclua-assessment.svg)

### Key takeaways

- **Engine owns Focus and Key control:** The formatter-managed `application.currentFocus` and `application.currentKeyMaster` properties live inside the Kernel's **Settings** module even when a document declares no `<media type="application/x-ginga-settings">` **Settings node** (A.3.5 p.110). While a script holds Key control, every key routes to it except **BACK**, which always returns control to the Engine (or one level up when inside a Nested document; [ADR: nested-ncl-documents](../adr/nested-ncl-documents.md)). Key releases always route to whichever consumer received the matching press.
- **In-process NCLua players, wire-only effects:** The Shell's **NCLua host** (`engine/shell/nclua`) runs one isolated Lua state (**NCLua player**) per active script presentation. Uncaught Lua errors abort only that media node. After each Reaction, the Shell publishes the MQTT batch first and then delivers lifecycle, property, and key instructions to the NCLua host; only resulting state changes and direct canvas drawing commands (`…/canvas`) cross the broker ([ADR: nclua](../adr/nclua.md)).
- **Pending pre-start attributions:** Setting a property on a sleeping NCLua object queues the attribution until the script starts, delivering it right before the script's presentation `start` event (A.4.5 p.188).
- **One synchronous exception:** Evaluating a function-mapped NCLua property in a Link assessment or `$role` parameter is the Kernel's single synchronous call into the Shell (bounded by a 500 ms deadline) so the Link resolves inside the same Reaction. All other script communication — including script-posted events entering via the Inbox and canvas drawing batches bypassing the Kernel — is asynchronous.

---

## Multi-device quiz: a question per phone

In a live game show, the receiver's own screen — the **Base device**, rendered by the Player — displays the current question, countdown, and shared score total, while each viewer answers on their phone — a **Remote device** registered in a device class through **TV 3.0 WebServices** (Annex C.6). Each registered phone receives its own replicated copy of the question node and tracks its own score.

*Normative basis:* Annex A.3.20 pp.152–161 (Tables A.31–A.33, Table A.34, A.3.20.4–A.3.20.5), A.3.17 pp.144–147 (Users API), Annex C (C.6 TV 3.0 WebServices).

> **Status:** The Remote-device half is **designed around** ([ADR: multi-device](../adr/multi-device.md)). Today, the Shell's **Remote Device Manager (RDM)** port stand-in (`engine/shell/rdm`) reports no registered devices and the Kernel's **Context Manager** stand-in reports one anonymous user, so nothing is replicated and single-screen execution is unaffected.

![Runtime sequence — multi-device quiz replication and per-device selection](diagrams/runtime-multi-device-quiz.svg)

### Key takeaways

- **Selective replication by Placement:** **Placement** determines where a node is presented — the Base device, a device class, or a single Remote device (A.3.4, A.3.10). Only nodes placed on a remote device class are replicated by the **Remote devices** module: once per connected device, each with fresh node and `<area>` ids and its own copies of bound Links, while the authored node stays sleeping (A.3.20.4). Base-device nodes are never copied.
- **Dynamic membership:** Whenever devices register or disconnect, or a `<descriptorSwitch>` changes Placement, copies are created or dropped inside the same Reaction. A newly joined phone receives a sleeping copy until the next Link action starts it; existing phones keep presenting their copies until they end.
- **Ordinary wire nodes with ownership checks:** Every replicated copy appears in `{doc}/nodes` tagged with its `device` id and uses standard per-node topics. The Player ignores nodes carrying a remote `device` id, while the WebServices bridge translates their Commands into Table A.31 messages. Incoming Table A.33 event reports advance a copy's state only when authenticated to its owning device via the Shell's RDM port; device stand-by pauses the copy and disconnection aborts it (Table A.34).
- **Per-device state and user adaptation:** Each replicated copy keeps independent property values (such as `score`), and the `user` field on Table A.33 selection reports identifies which viewer answered — enabling the **Context Manager** to adapt Links per device and matching user (A.3.20.5).
