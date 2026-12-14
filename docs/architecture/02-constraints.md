# 2. Constraints

This chapter lists the external standards, platform rules, and technical boundaries that shape Ginga-NCL's design.

---

## Normative constraints (ABNT NBR 25608:2025)

**ABNT NBR 25608:2025** specifies TV 3.0 application coding: **Annex A** defines NCL 4.0 and **Annex D** defines NCLua. Crucially, the norm standardizes **observable behaviour**, not internal software architecture.

- **Exact behaviour.** Event state machines (Table A.22), links and connectors, content time, node reuse, live editing commands (A.3.22.2), and the NCLua API (Annex D) must match the norm. Where the norm is silent or ambiguous, our interpretation is pinned by an executable conformance test citing the exact clause.
- **Implementer freedom.** Annex A explicitly leaves internal architecture to implementers (A.4.1 NOTE p.178), recommending only a modular split where media players act as formatter plug-ins. It names four conceptual Ginga-NCL components — *Remote Device Manager*, *Interaction Manager*, *Context Manager*, and *NCL Parser* (A.3.20.1 Figure A.6 p.152) — which [5. Building Blocks §The norm's roles](05-building-blocks.md#the-norms-roles) maps onto this codebase.
- **No wire protocol between AoP components.** The norm does not define an inter-process wire format between Ginga-NCL and Common Core components such as the Persistent Media Player, Profile Manager, Sensory Effect Renderers, or Interaction Modules (see [tv30-ecosystem.md §6](../research/arch/tv30-ecosystem.md#6-open-points-the-sources-leave)).
- **Target profiles.** Every document declares a profile via its `xmlns` (such as `MainDTVProfile`) and is validated against that profile's module set.
- **Resident font.** Noto Sans is the default resident font (§10.8 p.92, Table 12). The device provides it, so the Player ships no bundled font files.

---

## TV 3.0 platform conventions (WTVDI 2025)

The MQTT broker and its topic hierarchy come not from the ABNT norm, but from the **TV 3.0 experimentation platform** described in dos Santos et al., *"Uma Arquitetura para Experimentação de Novos Serviços na Plataforma Orientada a Aplicações da TV 3.0"* (WTVDI 2025, pp. 271–275; summarized in [tv30-ecosystem.md §5](../research/arch/tv30-ecosystem.md#5-what-others-built-the-wtvdi-2025-experimentation-platform)).

- **Loosely coupled components.** AoP components are built independently and meet only at a central MQTT broker. Retained `aop/…` topics hold shared platform state. Ginga-NCL plugs into this bus as one component.
- **Platform topics.** Ginga-NCL obeys the platform's topic schema:
  - `aop/{service}/currentApp` — active application id
  - `aop/{service}/{app}/path` — URL of the application bundle
  - `…/doc/nodes` — node inventory of the running document
  - `…/doc/<N1>/<N2>/…` — per-node state, values, actions, and events (Tables 1–2, Figure 4, p. 274)

  [Wire Contract](wire-contract.md) tags every topic as *platform*, *changed*, or *extension*.
- **Broker ownership.** In AoP mode, the platform owns and operates the broker. In standalone mode, this repository runs an identically configured Mosquitto container ([7. Deployment](07-deployment.md)).

> **Note on platform evolution:** The platform authors are developing a Redis-based state layer that is not yet published. Until a specification exists, the Wire Contract follows the WTVDI 2025 MQTT model. Transport details are isolated behind one adapter per participant to contain future changes ([11. Risks & Limitations](11-risks.md#the-platforms-redis-layer)).

---

## Technical constraints

| Area | Constraint |
|---|---|
| **Offline-first stack** | The full stack runs via Docker Compose and must build and rebuild offline from a warm layer cache ([ADR: offline-compose](../adr/offline-compose.md)). |
| **Single source of NCL truth** | Only the Engine executes NCL semantics (state machines, links, timers). Players and multimodal sensors are stateless peripherals that report only unpredictable inputs ([ADR: engine-and-peripherals](../adr/engine-and-peripherals.md)). |
| **Implementation languages** | **Engine & Launcher:** Go · **NCLua:** embedded in the Engine via `gopher-lua` ([ADR: nclua](../adr/nclua.md)) · **Player:** static browser app in JavaScript · **Multimodal component:** Python. |
| **Single verification gate** | `make check` runs formatting, vetting, unit tests, architectural import checks, conformance tests, Player tests/build, Launcher tests, and E2E scenario validation. Both pre-commit hooks and CI enforce it. |
| **Designed-around TV 3.0 seams** | External TV 3.0 Common Core services (TV 3.0 WebServices, Remote devices, Profile Manager, Sensory Effect Renderer, Persistent Media Player) are out of scope for standalone delivery. Each has an explicit architectural seam backed by a minimal stand-in ([5. Building Blocks §Designed-around seams](05-building-blocks.md#designed-around-seams)). |
