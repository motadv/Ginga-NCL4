# Wire Contract

The **Wire Contract** defines every MQTT topic, JSON payload, retain flag, and publish-ordering rule exchanged over the broker. The Engine is authoritative for this contract; [6. Runtime](06-runtime.md) shows these messages in action.

The topic hierarchy is based on the **WTVDI 2025 TV 3.0 experimentation platform** (dos Santos et al., WTVDI 2025, Tables 1–2 & Figure 4, p.274; [tv30-ecosystem.md §5](../research/arch/tv30-ecosystem.md#5-what-others-built-the-wtvdi-2025-experimentation-platform)) and refined in [ADR: per-node-topics](../adr/per-node-topics.md), [ADR: editing](../adr/editing.md), and [ADR: multi-device](../adr/multi-device.md).

Each topic in the tables below is tagged:

| Mark | Meaning |
|---|---|
| *platform* | Defined in WTVDI 2025 and used as specified |
| *changed* | In WTVDI 2025, with a refined payload or semantics (noted in the row) |
| *extension* | Added by Ginga-NCL beyond WTVDI 2025 |

The **Standalone** column indicates whether the topic is active in standalone mode (where the Launcher stands in for the AoP). Neither the Engine nor the Player knows which mode it runs in.

---

## Quick example: starting a video

When app `demo` opens on service `tv-service-01` and starts `<media id="intro" src="intro.mp4"/>` inside `<body id="b">`, the wire traffic looks like this (`{doc}` = `aop/tv-service-01/demo/doc`):

```text
# 1. AoP / Launcher announces the active app (retained)
aop/tv-service-01/demo/path                             → "http://launcher:8081/apps/demo/"
aop/tv-service-01/currentApp                            → "demo"

# 2. Engine publishes the document projection (retained, in publish order)
{doc}/nodes                                             → [{"id":"b","type":"body",...}, {"id":"intro","type":"media","mime":"video/mp4","src":"intro.mp4"}]
{doc}/b/intro/interfaces                                → []
{doc}/b/intro/left/attributionEvent/value               → {"fraction":0,"px":0}
{doc}/b/intro/presentationEvent/state                   → "sleeping"
{doc}/b/intro/presentationEvent/occurrences             → 0

# 3. Engine sends unretained actions (prepare + start)
{doc}/b/intro/preparationEvent/actionNotification       → {"action":"start"}
{doc}/b/intro/presentationEvent/actionNotification      → {"action":"start"}

# 4. Player loads media and reports preparation + first painted frame (unretained)
{doc}/b/intro/preparationEvent/eventNotification        → {"transition":"stops"}
{doc}/b/intro/presentationEvent/displayNotification     → {"report":"displayBegan","occurrence":0,"currentTime":0,"shownAt":1730000001240,"sentAt":1730000001242}

# 5. Engine transitions presentationEvent to occurring (retained)
{doc}/b/intro/presentationEvent/state                   → "occurring"
```

---

## Conventions

- **Document prefix `{doc}`:** `aop/{service}/{app}/doc`.
- **Hierarchical node paths:** Each composition adds one topic level. The first level below `{doc}` is the `<body>`'s `id` (or `<ncl>`'s `id` if the body has none; A.3.3), e.g., `{doc}/show/menu/video1/presentationEvent/state`. Interfaces sit at the same level as child nodes; readers distinguish them using `{doc}/nodes` and `…/interfaces`. A declared interface takes precedence over an event class of the same name. The Parser warns if the body id clashes with document-level names (`nodes`, `head`, `edit`, `keyEvent`, `devices`, `effects`).
- **Nested NCL documents:** A nested document's nodes live under its embedding NCL media's wire path: `…/<nclMedia>/<childBody>/…` ([ADR: nested-ncl-documents](../adr/nested-ncl-documents.md)).
- **The retain rule:** Durable state is **retained**; instantaneous events (actions, reports, keys, recognitions, edits, canvas traffic, metrics) are **never retained** ([8. Concepts §The retain rule](08-concepts.md#the-retain-rule)).
- **Typed JSON payloads:** All values are pre-resolved typed JSON (numbers as JSON numbers, geometry as `{"fraction": ..., "px": ...}`; [ADR: per-node-topics](../adr/per-node-topics.md)). Payloads never repeat a node's path — the topic itself identifies the node.

---

## App state

Platform-level lifecycle topics read before any document is loaded ([ADR: tv30-app-state](../adr/tv30-app-state.md)):

| Topic | Payload | Writer → Readers | Retained | Mark | Standalone |
|---|---|---|---|---|---|
| `aop/{service}/currentApp` | Active app id (empty string clears it) | AoP / Launcher → Engine, Player | yes | *platform* | yes |
| `aop/{service}/{app}/path` | Bundle base URL | AoP / Launcher → Engine, Player | yes | *platform* | yes |
| `aop/users` | Viewer data URL | Profile Manager → Context Manager | yes | *platform* *(designed around)* | no |
| `aop/currentUser` | User UUID | Profile Manager → Context Manager | yes | *platform* *(designed around)* | no |
| `aop/services`, `aop/currentService`, `aop/{service}/apps` | Platform metadata JSON / int | AoP → *(unused by Ginga-NCL)* | yes | *platform* | no |

---

## The document's projection

The Engine keeps the full bound document internally and publishes a live projection of its nodes, properties, and event states over MQTT.

### Document-level topics

| Topic | Payload | Retained | Mark | Standalone |
|---|---|---|---|---|
| `{doc}/nodes` | Array of `{id, type, mime, src, device, deviceId}` for every node in the presented document. `id` is the Composition path (or body id for the body); `type` is `body`, `context`, `switch`, or `media`; `mime` is Engine-resolved; `device` names remote placement only; `deviceId` is the RDM's id of a remote copy's device. | yes | *changed*: fixed schema + `device` | yes |
| `{doc}/head` | `{"fonts": […]}` — resolved head metadata needed by the Player. Future head metadata joins this JSON object rather than adding new topics. | yes | *extension* | yes |

### Per-node and per-interface topics

Under a node's wire path `…/{node}` (where `{event}` is `presentationEvent`, `preparationEvent`, `selectionEvent`, or `attributionEvent`; `<area>` anchors sit as interfaces under their media node):

| Topic | Payload | Writer | Retained | Mark |
|---|---|---|---|---|
| `…/{node}/interfaces` | `[{"id": "…", "kind": "area\|property\|port\|switchPort"}]` | Engine | yes | *changed*: typed list |
| `…/{node}/{event}/state` | `"sleeping"`, `"occurring"`, or `"paused"` (Table A.22) | Engine | yes | *platform* |
| `…/{node}/{event}/occurrences` | Integer | Engine | yes | *platform* |
| `…/{node}/{event}/actionNotification` | JSON action object (see [Actions](#actions)) | Engine | no | *changed*: JSON object |
| `…/{node}/{event}/eventNotification` | `{"transition": "stops"\|"aborts"}` (unpredictable transitions); the RDM adds `"device"`, the copy's `deviceId`, and the Engine hears a report on a node only from its device | Player / RDM | no | *platform* |
| `…/{node}/preparationEvent/prepared` | `true` or `false` | Engine | yes | *platform* |
| `…/{node}/selectionEvent/{key}/state`, `…/occurrences` | Same as any event | Engine | yes | *platform* |
| `…/{node}/selectionEvent/{key}/user` | Selecting user id | Engine | yes | *platform* |
| `…/{iface}/attributionEvent/value` | Pre-resolved, typed JSON value | Engine | yes | *changed*: typed JSON |
| `…/{node}/focus` | `"focused"`, `"selected"`, or empty to clear | Engine | yes | *extension* |
| `…/{node}/presentationEvent/displayNotification` | Display timing object (see [Reports](#reports-from-the-player)) | Player | no | *extension* |
| `…/{node}/canvas` | `{"width": W, "height": H, "ops": […]}` (D.4 draw batch) | NCLua host | no | *extension* |
| `…/{node}/canvas/read`, `…/canvas/answer` | Correlated canvas query / reply by request id | NCLua host ↔ Player | no | *extension* |

### Special property values

Every property the Engine manages gets a retained `attributionEvent/value` topic holding its resolved value or default (defaults are never omitted, so the Player fills in nothing). Property names appear verbatim as one topic level — dots included (e.g., `…/settings/application.currentFocus/attributionEvent/value`).

| Property | Wire semantics |
|---|---|
| `currentTime` | Published **only on a seek** (A.4.2.11). Start offsets travel in the `start` action's `"from"` field, so a `currentTime` update unambiguously means seek. |
| `freeze` | Published ahead of playback end. When `true`, the Player keeps the last frame on natural end; there is no separate `FROZEN` state topic. |
| `focusBorderColor`, `focusBorderWidth`, `focusBorderTransparency`, `focusSrc`, `focusSelSrc`, `selBorderColor` | Pre-resolved against `default.*` settings or norm defaults (A.3.13) for every focusable node. |

A set with `duration` on a property whose rule reads numbers, lengths or colours is a Gradual attribution (A.3.14 pp.141–142, [ADR: gradual-attribution](../adr/gradual-attribution.md)). While it runs, the retained value is the change itself; once it ends, pauses, stops or aborts, the value reached replaces it, and a resume sends the change again:

```json
{"from": {"fraction": 0.02, "px": 0}, "to": {"fraction": 0.51, "px": 0}, "startedAt": 1700000000000, "duration": 2, "steps": [0.25]}
```

`from` and `to` are the ends in the Player units the property's plain value uses (a colour as `#rrggbb`), `startedAt` the epoch ms the change started from, `duration` seconds, and `steps`, present only for a `by`, the share of the change each step covers, one per colour channel. The Player draws it on its own frames from `startedAt`, so a late joiner shows it where it is, and snaps to the next plain value.

### Focus

The Engine owns Focus; the Player simply renders the highlight from each node's retained `…/{node}/focus` topic ([ADR: per-node-topics](../adr/per-node-topics.md)):

- **`focused`** — node currently has focus (`focusBorderColor` / `focusSrc`).
- **`selected`** — node was activated (`selBorderColor` / `focusSelSrc`). Media holding Key control stay `selected` until control returns; all others stay `selected` from key press to key release.
- ***(empty payload)*** — node has neither focus nor selection (clears the retained topic).

Nested documents flag their own nodes independently. The Parser warns if any child node or interface is named `focus`.

### The settings node

A declared `<media type="application/x-ginga-settings">` appears in `{doc}/nodes` as an ordinary node (the Player renders nothing for it) and publishes every `application.*` and `default.*` value managed by the Engine.

If a document declares **no** settings node, Focus and Key control still work identically inside the Kernel ([ADR: per-node-topics](../adr/per-node-topics.md)) — Focus simply appears via per-node `focus` flags without settings node topics.

---

## Actions

Actions on `actionNotification` are compact JSON objects carrying only the parameters needed:

| Action | Event class | Example payload |
|---|---|---|
| `start` | `presentationEvent`, `preparationEvent` | `{"action": "start"}` or `{"action": "start", "from": 4.2}` |
| `stop` | `presentationEvent` | `{"action": "stop"}` or `{"action": "stop", "freeze": true}` *(Timed end only)* |
| `abort` | `presentationEvent` | `{"action": "abort"}` |
| `pause` / `resume` | `presentationEvent`, `preparationEvent` | `{"action": "pause"}` / `{"action": "resume"}` |

- Property sets travel as `attributionEvent/value` updates, not actions.
- Seeks travel as `currentTime` value updates, not actions.
- Discarding a preparation buffer is signaled by `preparationEvent/prepared` becoming `false`.
- A Commanded `stop` never carries `"freeze": true`, so any held frame clears immediately ([ADR: per-node-topics](../adr/per-node-topics.md)).

---

## Reports from the Player

The Player reports **only** what the Engine cannot predict ([ADR: engine-and-peripherals](../adr/engine-and-peripherals.md)) and never echoes actions back.

- **`eventNotification`** — unpredictable state transitions:
  ```json
  {"transition": "stops"}
  ```
  Used for natural media end (`presentationEvent`), preparation completion (`stops` on `preparationEvent`), or load failure (`aborts` on `preparationEvent`).
- **`displayNotification`** — actual screen playback timing for Display hold ([ADR: main-player-timing](../adr/main-player-timing.md)):
  ```json
  {
    "report": "displayBegan",
    "occurrence": 0,
    "currentTime": 0.0,
    "shownAt": 1730000001240,
    "sentAt": 1730000001242
  }
  ```
  `report` is one of `displayBegan`, `seeked`, `resumed`, `stalled`, or `playing`. `occurrence` is the node's retained `presentationEvent/occurrences` count when `start` arrived (0 if none), allowing the Engine to discard stale reports. `shownAt` is the epoch ms when the first frame painted at 1×.

> **Subscription depth limit:** To avoid echoing its own projection back via `{doc}/#`, the Engine subscribes to `eventNotification`, `displayNotification`, and `canvas/answer` using explicit single-level wildcards up to **16 levels below `{doc}`** (leaf included). Deeper reports are not received.

---

## Outside the node tree

Document-wide and service-wide topics that sit outside individual node subtrees:

| Topic | Payload | Writer → Readers | Retained | Mark | Standalone |
|---|---|---|---|---|---|
| `aop/{service}/display/{id}` | `{"id": "…", "screen": {"width": W, "height": H}}` (Last Will clears it) | Player → Engine | yes | *extension* | yes |
| `{doc}/keyEvent/eventNotification` | `{"transition": "starts"\|"stops", "key": "RED"}` | Player → Engine | no | *extension* | yes |
| `aop/{service}/multimodal/{class}/eventNotification` | `{"transition": "starts", "key": "POINTING_UP"}` | Multimodal → Engine | no | *extension* | yes |
| `{doc}/devices/{class}` | The class's available devices in availability order: `[{"id", "supportedTypes", "screenSize", "screenGraphicSize"}]`; no `supportedTypes` presents any type, empty clears the class (A.3.20.4, A.3.5 Table A.19) | RDM → Engine | yes | *extension* | no |
| `{doc}/effects` | One instruction for an `<effect>` element: `{"id", "type", "action", "properties"}`, `action` one of `prepare`, `start`, `pause`, `resume`, `stop`, `abort` and `set`, `properties` what the renderer runs with (A.4.8.1 p.190) | Engine → Sensory Effect Renderer | no | *extension* | yes |
| `{doc}/edit` | Editing command JSON (Table A.38 fields) | PBM / Launcher / WS → Engine | no | *extension* | yes |
| `{doc}/edit/stored` | Editing command JSON plus `entryPointUrl`, the URL of the document | PBM → Engine | no | *extension* | no |
| `{doc}/edit/result` | Editing outcome JSON | Engine → Edit sender | no | *extension* | yes |
| `aop/{service}/metrics` | Reaction or load Metric JSON ([Measurement](measurement.md)) | Engine → Harness (`NCL_METRICS=1`) | no | *extension* | yes |

### Notes on outside-the-tree topics

- **Keys are document-wide:** The Player reports raw press (`starts`) and release (`stops`) without knowing Focus; the Engine routes them to Focus, Selection, or `currentKeyMaster`.
- **Recognitions are service-scoped:** One topic per A.3.18 modality (`handPoseRecognitionEvent`, `voiceRecognitionEvent`, …). One-shot modalities send only `starts`; continuous modalities (like eye gaze) send `starts` and `stops`.
- **Effects leave the node tree:** `<effect>` elements are not in `{doc}/nodes` nor on per-node topics; the Engine drives their events itself, and the renderer follows the instructions on `{doc}/effects`, named by the element's `id`.
- **Edits use a single topic per document:** Keeps MQTT topic ordering intact and supports `<head>` edits. Broker edits default to `"scope": "document"` unless `"scope": "presentation"` is specified. Example edit command and result:
  ```json
  // Publish to {doc}/edit
  {"command": "addNode", "id": "e7", "compositeId": "tvPoll", "node": "<media id=\"poll\" src=\"poll.png\"/>"}

  // Engine replies on {doc}/edit/result
  {"id": "e7", "scope": "document", "command": "addNode", "outcome": "applied", "parentId": "tvPoll", "elementId": "poll"}
  ```
  `startDocument` takes Table A.38's `startTime`: `"0"` or none starts the document now, an RFC 9557 instant ahead waits for it, and one already past starts the document now at the point it would have reached, so each timed media's `start` carries its present position in `from`. The Engine publishes `{doc}/nodes` only once it is subscribed to `{doc}/edit`, so an edit sent on hearing the node list is not lost.

  An `addNode` whose `<media>` embeds an NCL document (A.3.5) reads that document from the App bundle with the edit. The command is `ignored`, with the `reason`, when the document is missing, invalid, outside the bundle or embeds the main document again.

  An edit on `{doc}/edit/stored` changes the document of an App that is not running (A.3.22.2), in the TV 3.0 testbed mode only: the Engine reads the document at `entryPointUrl`, applies the command without presenting anything and answers on `{doc}/edit/result` with the new `document`. It takes no `time`, no presentation scope and no `startDocument`, `stopDocument`, `pauseDocument` or `resumeDocument`. The Engine keeps nothing of it, so the sender waits for each result before the next edit of the same document.

  If an edit omits `id`, the Engine assigns `edit-N`. `outcome` is `scheduled`, `applied`, or `ignored` (with `reason`). When a removal leaves existing references dangling at Void ([ADR: void](../adr/void.md)), `voided` lists them under optional `links`, `ports`, `bindRules`, `defaultComponents`, and `mappings` arrays (e.g., `composite/link[0]`, `switch/bindRule[1]`). When a document-scoped edit changes the kept document, `document` carries the new NCL document in XML, with every editing result so far (A.3.22.2), so the PBM stores it and serves it when the application is launched again.

---

## Publish order

For each Reaction, the Broker adapter publishes outputs in a fixed sequence so subscribers see structure and properties before actions:

1. `nodes` and `interfaces`
2. Property `value`s
3. `prepared` flags
4. `state`, `occurrences`, and `focus` flags
5. Actions (`actionNotification`)

The Shell then waits for all QoS 1 **PUBACKs** before publishing the Reaction's **Metric**. Consumers like the E2E state adapter can buffer messages until the Metric arrives to observe atomic Reactions. The Player itself processes messages as they arrive and is eventually consistent within a Reaction.

---

## Delivery

- **QoS 1 pipelined:** The Engine publishes all messages in a Reaction at QoS 1 and awaits all PUBACKs together (nearly halving broker latency on 50-media bursts compared to sequential waits).
- **Unbounded broker queue:** Mosquitto runs with `max_queued_messages 0` so QoS 1 subscribers never drop messages during large app-open bursts ([7. Deployment](07-deployment.md)).
- **Browser cost:** A 200-media app open emits ~7,200 initial messages (~1.1 s at 8× CPU throttling); single-media reactions draw in ~5 ms across all tested slowdowns.

---

## A Player that joins mid-programme

A late-joining Player receives all retained topics (`nodes`, values, `prepared`, `state`, `occurrences`) and holds messages that arrive before `{doc}/nodes`. It mounts already-occurring or paused untimed media (images, text, HTML, and NCLua slots ready for the next canvas flush) without emitting `displayBegan`, while leaving timed media (audio/video) until their next start or seek and not restoring frozen frames ([11. Risks & Limitations](11-risks.md#snapshot-replay-and-tune-in-mid-programme)). In standalone mode, starting the Launcher clears `currentApp` before launching so connected Players always restart cleanly from the beginning.

---

## Contract hygiene

- **Golden topic tests:** `engine/wire/testdata` holds canonical topic strings and parsed components (including ambiguous interface/node cases). Engine, Player, Launcher, and E2E harness all verify against the same goldens.
- **Single adapter per participant:** Only `shell/broker` (Engine), `transport` + Web Worker (Player), and the state adapter (E2E harness) handle raw topic strings.
- **Versioning:** No contract version header exists while Engine and Player ship together; versioning will be added deliberately before supporting external Players.
