# 11. Risks & Limitations

This chapter captures four things a maintainer or reviewer needs to know:

1. **Technical risks** inherent in the architecture and how each is mitigated.
2. **Open design questions** deliberately deferred, along with the seams keeping them possible.
3. **Designed-around TV 3.0 integrations** that have interfaces and stand-ins rather than full implementations.
4. **Known capability gaps** summarized by subsystem.

> **Live backlog:** Individual bugs, norm divergences, and pending work items live in [GitHub Issues](https://github.com/motadv/NCL4/issues) rather than in this static document.

---

## Technical risks

| Risk | Impact | Mitigation |
|---|---|---|
| **Open broker in standalone mode** | Any client reaching the local broker can publish document-scoped edits, keys, or reports. | Access control is a platform responsibility (broker ACLs in AoP mode, WebServices tokens for companion bridges; [8. Concepts §Trust](08-concepts.md#trust)). |
| **WTVDI platform's upcoming Redis layer** | An unpublished Redis state layer in the WTVDI platform could change how AoP components exchange state. | Transport knowledge is isolated to one adapter per participant (`shell/broker`, Player `transport`, harness state adapter), pinned by topic golden files. |
| **Single-host clock assumption** | Running Engine and Player on separate hosts without synchronized clocks would skew Display hold timing and latency Segments. | Currently deployed on one host; Display hold falls back to `receivedAt` and logs a warning whenever `receivedAt − shownAt` is negative or `> 1 s`. |
| **Browser media clock quirks** | Chrome can run media clocks at half speed during the first ~450 ms of video with audio, or stall ~0.7 s waking an idle audio sink. | The Player reports `stalled`/`playing` from painted frames so Display hold pauses the playhead; the E2E harness keeps the audio sink awake with an inaudible tone. |
| **Broker message-queue overflow** | Mosquitto's default `max_queued_messages 1000` silently drops QoS 1 messages during large app-open bursts (> 1,040 messages). | `platform/broker/mosquitto.conf` sets `max_queued_messages 0`; AoP platform brokers must apply the same setting. |
| **Wire burst cost on slow CPUs** | Opening 200 media (~7,200 retained messages) takes ~1.1 s at 8× CPU slowdown, and simultaneous multi-media starts can stagger by 1–2 frames. | Measured and accepted; moving MQTT decoding to a browser Web Worker keeps main-thread rendering responsive on multi-core devices. |
| **Synchronous NCLua assessment blocking** | A slow Lua property getter blocks the Shell event loop for up to 500 ms; calling a canvas read inside a getter always times out. | Strictly limited to the single A.4.5 assessment port with a hard 500 ms timeout ([8. Concepts §Where the loop waits](08-concepts.md#where-the-loop-waits)). |
| **`gopher-lua` vs. Lua 5.1 differences** | Scripts relying on weak tables, `__gc`, `goto`, or yielding inside `pcall` can behave differently from standard Lua 5.1. | Lua is imported in only two packages (`shell/nclua` and `ncl/parser/boundrule`), allowing the VM to be swapped in one place if needed. |
| **Plain-data state copying overhead** | Deep-copying Kernel state on every Reaction makes per-Reaction CPU time higher than a mutable in-place engine, growing with document size ([Measurement §Before and after](measurement.md#before-and-after)). | Copy-on-write sharing of unchanged document/runtime subtrees is a straightforward future optimization that preserves the pure Kernel contract. |
| **Long-run timer drift** | Delayed actions could accumulate drift over hours of playback. | Due timers use their exact scheduled due time as `now` (never wall clock), verified on demand by `TestAChainOfDelaysNeverDrifts`. |
| **No Wire Contract version field** | Breaking wire changes would fail silently against an older Player. | Engine and Player currently ship together via Docker Compose; versioning will be introduced deliberately once external Players exist. |
| **Multimodal MediaPipe version pin** | `platform/multimodal/` depends on MediaPipe `< 0.10.30` (legacy Solutions API). | Migrating to the MediaPipe Tasks API requires bundling model assets at image build time to preserve offline Compose builds. |

---

## Open questions

These four areas are deliberately out of current scope, but the architecture preserves clean seams so each can be tackled later without structural rewrites.

### Snapshot, replay and tune-in mid-programme

- **Question:** How should a Player joining mid-programme catch up to media already playing, or how should an Engine snapshot and restore a running presentation?
- **Current behaviour:** A late-joining Player receives retained state (`nodes`, property values, `prepared`, event `state`/`occurrences`), holds messages that arrive before `{doc}/nodes`, and mounts already-occurring or paused untimed media (images, text, HTML, and NCLua slots awaiting their next flush), while skipping timed media (audio/video) until their next start or seek and not restoring frozen frames.
- **Seams keeping it open:** Kernel state is plain copyable data; content anchors are stored as playhead positions rather than wall-clock deadlines; and the MQTT retain rule already delivers durable state to late subscribers.

### Common Core peers

- **Question:** How will Ginga-NCL talk over the wire to TV 3.0 Common Core peers — specifically the Sensory Effect Renderer (A.4.8.1 p.190) and Persistent Media Player (NBR §7.6) — given that NBR 25608 defines no wire protocol for them?
- **Seams keeping it open:** Dedicated Shell adapters (`shell/sensoryeffect` and `shell/persistentmedia`) driven by Kernel outputs; the sensory effect one publishes on `{doc}/effects`, the persistent media one is still a no-op stand-in.

### Stated semantics for preparation, NCLua and editing

- **Question:** Existing formal models of NCL (NCM, HTG, Smix) do not cover NCL 4.0 preparation, embedded NCLua, live editing, or screen-driven display timing ([NCL Semantics §Toward a formal model](ncl-semantics.md#toward-a-formal-model)).
- **Seams keeping it open:** `kernel.Handle(state, input) → (state, outputs)` matches synchronous kernel semantics; Preparation, NCLua, and Editing are isolated Kernel modules; and the Conformance suite serves as an executable specification in the meantime.

### The platform's Redis layer

- **Question:** How will the WTVDI platform's in-progress Redis layer change inter-component state sharing?
- **Seams keeping it open:** Exactly one transport adapter per participant (`shell/broker`, Player `transport`, harness state adapter), tested against shared topic golden files.

---

## Designed around, not delivered

TV 3.0 Common Core integration is designed around with explicit seams and minimal stand-ins ([5. Building Blocks §Designed-around seams](05-building-blocks.md#designed-around-seams)):

| Integration | Current limitation |
|---|---|
| **TV 3.0 WebServices bridge** | Presentation-scoped edits (`C.6.4.10`) have a wire path, but node control (`C.6.4.9`) has no bridge path yet. |
| **Private Base Manager** | No broadcast DASH `<Event>` decoder; the Launcher stands in for transport edits. |
| **Remote Device Manager & Context Manager** | Stand-ins report no remote devices and one anonymous user. Per-user link scoping, `<userProfile>` validation, device stand-by, and platform device/user list wiring are not connected yet. |
| **Sensory Effect Renderer** | The Engine drives `<effect>` events itself and does not wait for the renderer's notifications (A.4.8.2): preparation ends at once, and a renderer losing its actuator does not end the effect. |
| **Persistent Media Player** | The Shell adapter exists and receives Kernel instructions, but its stand-in drops them. |
| **Platform-provided settings** | `system.*` and `default.*` settings groups are not seeded from a TV receiver environment, so rules reading them see empty strings unless declared in the document. |

---

## Known limitations

High-level capability gaps currently tracked on [GitHub Issues](https://github.com/motadv/NCL4/issues) (and pinned by `pending` Conformance cases where normative):

- **Parser:** Some edge-case validations are incomplete — including strict Table A.20 MIME-type validation on `<media>`, rejecting certain unknown child elements during decode, referrer cycle/duplicate-area checks, `importNCL` URI query/fragment handling, 3D region audio angles (`azimuthal`/`polar`/`direction`), and non-second time formats or spatial/text `<area>` anchors.
- **Presentation control:** Starting via a Link's `<bind descriptor>` does not yet apply that descriptor; `visible` on `<context>`/`<body>` does not cascade to children; a composite can end while a child Link is still evaluating; composite cascades are not strictly ordered across mixed node types; and a few ambiguous switch/reuse/stall norm readings remain open for decision.
- **Links:** Several connector attributes are parsed but not yet evaluated — condition `delay`, `<attributeAssessment>` `offset`, `<compoundStatement>` `isNegated`, and top-level `<compoundAction>` `delay`. `seq` ordering between simple and nested actions and `$name` prefix substitution also have known edge cases.
- **Content time & Display hold:** Seeking past intrinsic media duration without `explicitDur` and rejecting seeks on live streams (`dtv:`) require duration/live metadata from the Player wire. A couple of edge cases remain around occurrence counting on area starts and suffixed `currentTime` values.
- **Preparation:** Edge cases remain around late `stops` reports from discarded loads, missing HTML pages reporting `stops` instead of `aborts`, and Reuse-group shared buffer coordination (paused member blocking another, anchor mismatch, or `startPreparation` on already-occurring media).
- **Interaction:** Pointer events are not reported by the Player; key selection events currently begin and end immediately on key press rather than spanning press-to-release; and focus handling on all-Referrer Reuse groups has known edge cases.
- **Editing:** `addNode` does not yet support nodes with `refer`; `<head>` base editing commands and `saveDocument` are not implemented.
- **NCLua:** Annex D network, storage, and security event classes/APIs (`tcp`, `udp`, `http`, `sms`, `dir`, `persistent`, `signature`, `digest`, `cipher`, D.7–D.14) and the `io` library are not implemented. Rebuilding canvases for a reconnecting Player, closing orphaned attributions when an object sleeps, and Reuse-member event monitoring also have open gaps.
- **Player:** Several Table A.21 properties (`fit`, `scroll`, sound levels), visual transition effects (`<transitionBase>`), `ncl-mirror://` media sources, and full Web Worker MQTT decoding are not yet implemented in the browser Player.
