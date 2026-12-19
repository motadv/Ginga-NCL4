# 3. Context

This chapter defines the boundary of **Ginga-NCL** — this repository's **Engine** (the Go process that interprets NCL 4.0 synchronization logic) and **Player** (the browser page that renders the receiver's screen, called the **Base device**, A.3.4) — and shows every external system and person it interacts with.

Ginga-NCL runs in two **Operating contexts**:

- **AoP mode** — embedded inside a Brazilian TV 3.0 **Application-oriented Platform (AoP)** (ABNT NBR 25608:2025 §6) alongside Ginga-HTML5 and the **TV 3.0 Ginga Common Core** (shared receiver services).
- **Standalone mode** — running on its own for local development and automated end-to-end (E2E) testing, with a local MQTT broker and a **Launcher** standing in for the AoP.

> **Key rule:** Neither the Engine nor the Player has a mode flag. Both subscribe to and publish the exact same MQTT topics in both Operating contexts — only *who* publishes the platform topics and serves the application files changes.

The **MQTT broker** is drawn as external platform infrastructure even in standalone mode. The ABNT norm does not mandate a broker; the broker and its `aop/…` topic hierarchy come from the **WTVDI 2025 TV 3.0 experimentation platform** (dos Santos et al., 2025; [2. Constraints §TV 3.0 platform conventions](02-constraints.md#tv-30-platform-conventions-wtvdi-2025)), so conceptually the bus belongs to the platform rather than to Ginga-NCL.

### Diagram legend

| Visual style | Meaning |
|---|---|
| **Solid purple box** | **Ginga-NCL** — this repository's core system (Engine + Player) |
| **Amber cylinder** | **MQTT broker** — platform message bus holding retained AoP and document state |
| **Slate grey box** | Platform service, peer engine, Launcher, or E2E test harness |
| **Green box** | **Multimodal component** — built here as a stand-in for Common Core Interaction Modules |
| **Dashed box / edge** | *Designed around* — a normative TV 3.0 component reserved by an explicit seam, not built here |

---

## AoP mode (TV 3.0 receiver)

In a TV 3.0 receiver, Ginga-NCL sits next to Ginga-HTML5 as one of the AoP's two presentation engines, above the TV 3.0 Ginga Common Core (ABNT NBR 25608:2025 §6 p.14; [tv30-ecosystem.md §1](../research/arch/tv30-ecosystem.md#1-where-the-norm-places-ginga-ncl)). An application is packaged as an **App bundle** (a self-contained folder of NCL documents, media assets, and Lua scripts); whichever bundle the AoP selects for a service becomes its **Active app**, and both the Engine and the Player follow switches without restarting.

![Ginga-NCL in AoP mode — system context](diagrams/context-aop.svg)

### Neighbours in AoP mode

External TV 3.0 Common Core services outside standalone Ginga-NCL scope are *designed around*: each has an explicit seam in the Engine backed by a minimal stand-in today so a full receiver integration can plug in without restructuring the Engine ([5. Building Blocks §Designed-around seams](05-building-blocks.md#designed-around-seams)).

| Neighbour | Role in TV 3.0 / NCL | What crosses the boundary | Status |
|---|---|---|---|
| **AoP services** *(Application Catalog & Lifecycle Manager)* | Chooses which application is active on a digital TV (DTV) service and hosts its files (NBR §6 p.14). | Retains `aop/{service}/currentApp` and `aop/{service}/{app}/path` ([ADR: tv30-app-state](../adr/tv30-app-state.md)); serves the App bundle and media over HTTP at `path`. | Provided by the WTVDI platform |
| **MQTT broker** | Decouples AoP components and stores shared platform and presentation state as retained topics. | Every control, state, input, edit, canvas, and Metric message between Ginga-NCL and the platform ([Wire Contract](wire-contract.md)). | Provided by the platform |
| **Ginga-HTML5** | Peer presentation engine for HTML5 broadcaster applications (NBR §6 p.14). | Nothing directly — runs alongside Ginga-NCL on the same platform. | Normative peer |
| **Multimodal component** | Senses viewer modalities (such as hand pose or voice) and reports **Recognitions** — detected user intents that NCL binds like remote keys (A.3.18). | Publishes unretained Recognitions on `aop/{service}/multimodal/…` (service-scoped because camera/microphone consent is per service). | Built here as a stand-in for Common Core Interaction Modules (NBR §7.9 p.27) |
| **Private Base Manager (PBM)** | Delivers broadcaster **live editing commands** (adding, updating, or removing NCL elements at runtime, A.3.22.2) arriving in the broadcast stream. | Translates MPEG-DASH `<Event>`s into **document-scoped** edits (changes to the document itself that survive restarts) on `{doc}/edit`. | Designed around (no DASH parser built; Launcher stands in standalone) |
| **TV 3.0 WebServices** | Exposes receiver REST APIs and WebSocket channels to local apps and home-network devices (Annex C). | Publishes **presentation-scoped** edits (changes affecting only the running presentation, C.6.4.10 p.247), reads `{doc}/edit/result`, and bridges Remote device WebSockets (Tables A.31–A.33) to per-node MQTT topics. | Designed around (node-control route C.6.4.9 has no path yet) |
| **Remote devices** | Home-network screens or actuator hosts registered under a device class to present copies of NCL nodes placed on that class (A.3.20). | Receive node metadata and actions and report event transitions back through TV 3.0 WebServices ([ADR: multi-device](../adr/multi-device.md)). | Device lists from an external RDM on `{doc}/devices/{class}`; with none, no nodes are copied |
| **Profile Manager** | Supplies viewer profile attributes so NCL documents can adapt content and links per viewer (A.3.17 p.145; NBR §8.7). | Feeds viewer profiles into the Engine's Context Manager. | Designed around (`contextmanager` reports one anonymous user) |
| **Sensory Effect Renderer** | Drives physical actuators (light, wind, vibration, scent) for NCL `<effect>` elements — one renderer instance per effect (A.4.8.1 p.190). | Receives effect lifecycle and property instructions on `{doc}/effects` and drives each actuator through its Device API. | Instructions published on `{doc}/effects`; with no renderer subscribed, they go unheard |
| **Persistent Media Player** | Plays continuous broadcast or broadband media across application switches (NBR §7.6 pp.18–20). | Receives playback control instructions from Ginga-NCL. | Designed around (`shell/persistentmedia` drops instructions) |

---

## Standalone mode (development & E2E testing)

Standalone mode lets developers author applications and run automated verification without deploying a full TV 3.0 receiver stack. A lightweight **Launcher** (`ncl-launch`) stands in for both the AoP and the Private Base Manager: it serves App bundles over HTTP, publishes the retained `currentApp` and `path` topics, and forwards editing commands onto `{doc}/edit`.

Automated end-to-end verification also runs in this Operating context. A **Scenario** checks one complete interactive behaviour on a real App bundle across every participant; the **Scenario harness** (`e2e/`) drives Scenarios by launching apps and posting edits through the Launcher's HTTP API, driving the Player in headless Chrome (key presses and on-screen stage checks), reading document state and **Metrics** (Engine timing and work records for each **Reaction** — one input processed to completion) from the broker, and publishing simulated Recognitions.

![Ginga-NCL in standalone mode — system context](diagrams/context-standalone.svg)

Every app switch in standalone mode — whether triggered from the `ncl-launch <app>` CLI, the Launcher web UI, or the Scenario harness — flows through the Launcher's HTTP server, making it the single publisher of `currentApp` and `path`. Likewise, broadcast-style edits from `ncl-launch edit` or the Scenario harness pass through the Launcher (`POST /edit/{doc}`) onto `{doc}/edit`. See [5. Building Blocks §Launcher](05-building-blocks.md#launcher) and [7. Deployment](07-deployment.md).

---

## What crosses the broker (and what stays off it)

The Engine parses an App bundle into a **Bound document** (the full, reference-resolved NCL document graph with all links, rules, and descriptors) and keeps it entirely in memory. Instead of shipping raw NCL XML or internal state over MQTT, the Engine publishes a lightweight **Projection** — the inventory of nodes and each node's live presentation state — using the WTVDI per-node topic hierarchy ([Wire Contract](wire-contract.md)).

| Travels over MQTT | Stays off MQTT |
|---|---|
| Active app state (`currentApp`, `path`) | App bundles, NCL XML, Lua source files, fonts, and media files (fetched over HTTP from `path`) |
| Document Projection (`doc/nodes`, `doc/head`, per-node event states, occurrences, actions, `prepared` flags, pre-resolved property values, focus flags) | The full Bound document model and runtime state (stay inside the Engine) |
| Player reports: **Display record** (retained Player presence and screen size), natural ends, playback display timing, and raw remote keys | **NCLua** (Lua scripting in NCL, Annex D) execution, Lua VM state, and synchronous A.4.5 property assessments (run inside the Engine) |
| Multimodal Recognitions (`aop/{service}/multimodal/…`) | Document- and Player-facing **Diagnostics** (typed warnings/errors from parsing, execution, or rejected edits are logged locally — and summarized inside opt-in Metrics — never sent to the Player) |
| Live editing commands (`{doc}/edit`) and their results (`{doc}/edit/result`) | |
| NCLua canvas drawing batches and rendering-dependent reads (`canvas`, `canvas/read`, `canvas/answer`) | |
| Performance Metrics (`aop/{service}/metrics`, only when `NCL_METRICS=1`, including summarized Warn/Debug Diagnostics for test observers; see [Measurement](measurement.md)) | |
