# NCL Semantics

This chapter is a concise runtime reference for **what the Kernel does with an NCL 4.0 document**: event state machines, composite derivation, links, content time, preparation, switches, reuse, settings, focus, and live editing. Every rule cites ABNT NBR 25608:2025 Annex A (or Annex D for NCLua) and names the owning Kernel module ([5. Building Blocks §Level 3: The Kernel](05-building-blocks.md#level-3-the-kernel)).

> **Norm interpretations:** Where the norm is silent or ambiguous, our reading is pinned by an executable case in `conformance/` citing the clause. Only cross-cutting architectural choices become ADRs ([9. Decisions](09-decisions.md)).

---

## Events

An **Event** is a timed occurrence that a Link condition can react to (A.3.9 pp.125–128). NCL defines four kinds:

| Kind | Defined on | Occurring while… | Norm |
|---|---|---|---|
| **Presentation** | A media's whole content (Lambda anchor), an `<area>`, or a composite | Its information units are displayed | A.3.9 pp.125–127 |
| **Selection** | A media or `<area>`, per key | Being selected (in practice, key press to release) | A.3.9 p.128 |
| **Attribution** | A node property | Its value is changing (an instant for plain sets) | A.3.9 p.128 |
| **Preparation** | A media or temporal `<area>` (never a composite) | Its content is loading into the Player's buffer | A.3.9 p.128, A.4.2.10 |

- **Recognitions** (`onHandPoseRecognition`, `onVoiceRecognition`, etc.; A.3.18) behave like Selection events for other modalities. The **Interaction** module matches each arriving recognition against every presented object bound to that modality; binds targeting an `<area>` match only while that area's presentation is occurring or paused (A.3.9 p.125, A.3.18 p.149).
- **Event attributes:** Every event tracks `occurrences` (number of non-abort `occurring → sleeping` transitions). Presentation and attribution events track `repetitions` (integer or `indefinite`). Preparation events track `prepared` (`true` on `stops`, `false` when the buffer is released; A.3.9 p.126).

*Conformance suites:* `conformance/A.3.9/events/`, `conformance/A.3.13/focus/`, `conformance/A.3.18/recognition/`, `conformance/A.3.6/properties/`, `conformance/A.3.14/animation/`, and `conformance/A.4.2/preparation/`.

---

## The event state machine

*Owned by **Presentation control** (the only module that mutates Table A.22 state machines).*

Every Event shares the same three-state machine from Table A.22 (A.3.9 p.127, Figure A.2 p.126):

```mermaid
stateDiagram-v2
  direction LR
  [*] --> sleeping
  sleeping --> occurring: start / starts
  occurring --> sleeping: stop or natural end / stops<br/>(occurrences + 1)
  occurring --> sleeping: abort / aborts<br/>(repetitions := 0)
  occurring --> paused: pause / pauses
  paused --> occurring: resume / resumes
  paused --> sleeping: stop / stops<br/>(occurrences + 1)
  paused --> sleeping: abort / aborts
```

- **Legal transitions:** Any `(state, action)` pair absent from Table A.22 is a no-op (no state change, no wire output, no Link trigger) — e.g., `start` on an already-occurring event or `resume` on a sleeping one.
- **Repetitions:** On `stops`, if `repetitions > 0`, it decrements and restarts the event after `repeatDelay` (A.3.9 p.127, A.4.2.2 p.180). `abort` resets `repetitions` to 0.
- **Origin:** Every transition records its Origin (`Commanded`, `Timed`, `Reported`, `Displayed`, `Followed`, or `Invalidated`), which governs wire emission without affecting Link evaluation ([8. Concepts §Origin](08-concepts.md#origin)).

*Conformance suite:* `conformance/A.3.9/events/`.

---

## Composites

*Owned by **Presentation control**.*

A composite (`<body>`, `<context>`, `<switch>`, or embedded NCL media) has no content of its own; its presentation Event is **derived** from its children (A.3.9 p.127, A.4.4 pp.186–187):

```mermaid
stateDiagram-v2
  direction LR
  state "sleeping" as s
  state "occurring" as o
  state "paused" as p
  [*] --> s
  s --> o: a child starts
  o --> p: no child occurring,<br/>at least one paused
  p --> o: a child occurring
  o --> s: every child sleeping and<br/>no Link under evaluation
  p --> s: every child sleeping
  o --> s: abort applied to the composite itself
```

- **Derivation rules:** Occurring while any child occurs (or any owned Link is evaluating); Paused when no child occurs and at least one child's main event is paused; Sleeping otherwise.
- **Aborts are never derived:** A composite aborts only when aborted directly (A.4.4 p.187). The Kernel moves the composite to `aborts` first before aborting children so the last child cannot derive a `stops` first ([ADR: one-ordered-reaction](../adr/one-ordered-reaction.md)).
- **Switches & nested NCL media:** A `<switch>` mirrors its chosen child (never occurring if no rule or default matches; A.4.4 p.187). An embedded NCL `<media>` acts as a composite over its child document's `<body>`, with `<area label="p">` mapping to child `<port id="p">` ([ADR: nested-ncl-documents](../adr/nested-ncl-documents.md)).

### Action cascades & Link suspension

| Action on composite | Propagates to | Composite's Links |
|---|---|---|
| `start` | Events mapped by its `<port>`s (A.4.3.3) | Active |
| `stop` | Every child's presentation Event (A.4.3.4) | **Suspended** — pending actions dropped |
| `abort` | Every child's presentation Event (A.4.3.5) | **Suspended** — pending actions dropped |
| `pause` | Every currently occurring child (A.4.3.6) | **Suspended** until resume, stop, or abort |
| `resume` | Only children paused by that pause (A.4.3.7) | **Resumed** |

*Conformance suites:* `conformance/A.3.9/events/`, `conformance/A.4.3/composites/`, and `conformance/A.4.3/link-suspension/`.

---

## Links

*Owned by **Links**.*

A Link binds document Events to the condition and action roles of a causal connector (A.3.8–A.3.9 pp.124–135).

### Conditions

- **Triggers** fire at the exact instant of a matching event transition (including `key` for keyed events).
- **`and` latches** retain partial progress across transitions until every trigger has fired, and clear on Link suspension.
- **Assessments** (`<assessmentStatement>`, `<attributeAssessment>`) read current event state, occurrences, repetitions, or property values live — seeing everything changed earlier in the same Reaction. Function-mapped NCLua properties use the Kernel's single synchronous query to the NCLua host (A.4.5 p.188).

### Actions & delays

- **`seq` execution:** Actions initiate in document order without waiting for prior actions to complete (A.3.9 p.133).
- **Delays & parameters:** Bind delays schedule individual actions; Link-level delays advance a `seq`. A `<bindParam>` replaces a `<linkParam>` of the same name (never adds to it; A.3.8 p.124). Delays are guaranteed never to fire early (A.3.9 p.133).
- **Late addressing:** Every Link action carries an unresolved Address until handled so earlier actions in a `seq` can freeze `<switch>` choices before later actions resolve ([ADR: kernel-and-shell](../adr/kernel-and-shell.md)). Stop, abort, pause, and resume ignore the final anchor while still following the port path (A.4.2.2–5); dangling paths resolve to Void ([ADR: void](../adr/void.md)).

### One ordered reaction per transition

Because ABNT NBR 25608 leaves the order among Links fired by one Trigger unspecified ([link-evaluation-order.md](../research/investigations/link-evaluation-order.md)), Ginga-NCL defines a strict depth-first reaction sequence ([ADR: one-ordered-reaction](../adr/one-ordered-reaction.md)):

1. **Record output** for the transition (so `onBegin A → start B` never emits B before A).
2. **Release Switch resolution** if the event ended (so `onEnd A → start A` re-evaluates switch rules; A.3.10 p.136).
3. **End parent pause** if this transition wakes the parent (so parent Links observe it).
4. **Dispatch to Links** depth-first and interleaved: transitions caused by one Link complete their own reactions before the next Link checks its conditions.
5. **Derive the parent composite** last (so `onEnd B → start C` between siblings keeps their parent occurring cleanly).

This matches Lima's Smix kernel discipline. Portable NCL documents should not depend on ordering between sibling Links sharing one trigger.

*Conformance suites:* `conformance/A.3.9/links/`, `conformance/A.4.2/addressing/`, and `conformance/A.4.4/reaction/`.

---

## Content time

*Owned by **Content time** and **Display hold**.*

Each presenting media instance has one **playhead** running at rate `1.0`, shared by its Main event and all monitored `<area>` anchors (A.4.2.11). The Engine arms every anchor edge, `explicitDur`, and repetition against this playhead — the Player never tracks anchors ([ADR: main-player-timing](../adr/main-player-timing.md)).

```mermaid
stateDiagram-v2
  direction LR
  state "Pending start<br/>(Event sleeping)" as pend
  state "playhead held<br/>at the authored position" as held
  state "playhead moving<br/>with the content shown" as run
  state "playhead stopped" as stop
  [*] --> pend: start, Player there
  [*] --> run: start, no Player
  pend --> run: displayBegan (Event starts)
  run --> held: seek, or resume
  held --> run: seeked or resumed
  run --> stop: pause, or stalled
  stop --> held: resume
  stop --> run: playing
  pend --> [*]: stop or abort (no transition)
```

- **Main event & Offset-time:** Starting a media targets either its Lambda anchor or a specific `<area>` (the *Main event*); when the Main event ends, the entire media stops (A.4.2.1, A.4.2.9). Starting with a nonzero offset (after a sleeping `currentTime` seek) moves the Main event and already-active areas to `occurring` silently, without counting skipped areas as occurrences (A.4.2.1 pp.179–180).
- **Authored position, screen timing:** On every discontinuity (`start`, `seek`, `resume`), Content time classifies anchors from the authored position while Display hold freezes the playhead until the Player reports the painted frame (`displayBegan`, `seeked`, `resumed`), then resumes from `currentTime + (receivedAt − shownAt)` (5 s backstop; immediate pass-through when no Player Display record exists).
- **Seek:** Setting `currentTime` notifies an attribution event and repositions the playhead; normal playback progression never emits attribution events (A.4.2.11 p.184).
- **Natural vs. Timed end & Freeze:** Media with an explicit end (`explicitDur` or `<area>` `end`) stop on the Engine clock (`Timed`); open-ended media stop when the Player reports natural end (`Reported`). With `freeze="true"`, the Player keeps the last frame while the event is `sleeping` until restarted or the parent composite ends (A.3.11).

*Conformance suites:* `conformance/A.4.2/content-time/`, `conformance/A.4.2/seek/`, and `conformance/A.3.9/events/`.

---

## Preparation

*Owned by **Preparation** ([ADR: per-node-topics](../adr/per-node-topics.md)).*

- Every start of an unprepared media runs `preparation: starts → stops` before `presentation: starts` (A.4.2.1, A.4.2.10 p.183). Presentation `start` is dispatched without blocking on `prepared`; normative order holds because the Player reports preparation `stops` before `displayBegan` (and any missing `stops` is applied first).
- Prepared buffers persist across repeated presentations until the parent composition ends (A.3.9 p.126), at which point `prepared` becomes `false` (aborting any in-flight preparation).
- Pausing a preparation holds back completion until resumed; starting a different temporal anchor invalidates any previously prepared anchor (A.4.2.10 pp.183–184).

*Conformance suite:* `conformance/A.4.2/preparation/`.

---

## Switches

*Owned by **Presentation control**.*

A `<switch>` or `<descriptorSwitch>` evaluates its `<bindRule>`s in document order, falling back to `<defaultComponent>` / `<defaultDescriptor>` (A.3.10 pp.135–136). Resolution happens during Addressing when reached by a `start` and stays **frozen** until the switch ends, preventing mid-presentation rule changes from re-routing active media. `<switchPort>` keeps all branches bound in the Parser and selects the resolved branch at runtime.

*Conformance suites:* `conformance/A.3.10/switches/` and `conformance/A.4.2/addressing/`.

---

## Reuse

*Owned by **Presentation control**.*

An element with `refer` (a **Referrer**) inherits attributes and children from its **Referent** (A.3.12 pp.137–139):

- **Media Reuse groups (`instSame` / `gradSame`):** Share a single **Presentation instance** (one playhead, one property set, one Player object). Starting any member starts the Referent and all `instSame` members; stop/abort/pause/resume on any member affects all presented members. A `gradSame` member joining an already-playing instance transitions to `occurring` immediately without waiting for a display report, ignoring its start anchor so it never disrupts ongoing playback.
- **`instance="new"` (default):** Gives the Referrer its own independent Presentation instance.
- **Context & switch Referrers:** Instantiate independent copies of their child subtrees, distinguished by Composition path (`menu/icon` vs. `menuAgain/icon`).
- **Start values:** A Presentation instance starts with its initial values overlaid with the latest values set while sleeping (A.4.2.6 p.182), plus starting group members' values (first in document order wins on conflict). Values remain readable after the presentation ends until the next start.
- **Imported documents:** An imported document's `<body>` acts purely as a template — its nodes have no runtime events and its links never fire (A.3.12 p.138). Documents are deduplicated by resolved URI.

*Conformance suite:* `conformance/A.3.12/`.

---

## Settings and Focus

*Owned by **Settings** and **Interaction**.*

- **Settings groups (Table A.17, A.3.5 p.110):** Every document (including nested documents) owns its own `application` group (`currentFocus`, `currentKeyMaster`, `virtualKeyboard`, `virtualKeyboardLayout`), even when no `<settings>` node is declared in XML. Declaring a settings node simply exposes those properties to Links. `default`, `system`, `user`, and device-class groups are shared.
- **Focus & Key control (A.3.13 pp.140–141):** Arrow keys move focus across `focusIndex` values, updating `application.currentFocus`. Activating a focused node with its own navigation (an NCLua script or nested NCL media) assigns `application.currentKeyMaster` to it; all subsequent keys route to the key master until **BACK**, which always returns control up one level ([ADR: per-node-topics](../adr/per-node-topics.md)).

*Conformance suites:* `conformance/A.3.5/settings/`, `conformance/A.3.13/`, `conformance/A.4.5/nclua/`, and `conformance/D.3/lua-state/`.

---

## Editing

*Owned by **Editing** ([ADR: editing](../adr/editing.md)).*

The Kernel maintains two documents (D.5.6 p.386, A.3.22 p.169): the **kept document** (bound document + document-scoped edits) and the **presented document** (kept document + presentation-scoped edits). Every edit is validated against copies of the whole document before splicing; removed nodes are aborted before leaving the tree. Either scope may pause a document, while only document-scoped edits may resume it (A.4.1 p.178).

*Conformance suite:* `conformance/A.3.22/editing/`.

---

## Toward a formal model

Writing a complete formal operational semantics for NCL 4.0 is dissertation work outside this reference ([formal-semantics.md](../research/arch/formal-semantics.md)), but the Kernel is intentionally structured to support one:

- `kernel.Handle(state, input) → (state, outputs)` has the exact shape of a synchronous reactive kernel (like Lima's Smix `cycle`; [reactive-interpreters.md](../research/arch/reactive-interpreters.md)).
- Existing literature models NCM structure, HTG runtime/editing, and a synchronous Smix subset, leaving **preparation, NCLua, and screen-driven timing** as open formalization areas.
- Until a formal proof exists, the `conformance/` suite serves as the executable specification of this chapter.
