# 1. Architecture Overview

**Ginga-NCL (NCL-TV30)** is an execution engine for **NCL 4.0** — the declarative multimedia language used by interactive applications in the Brazilian **TV 3.0** standard (ABNT NBR 25608:2025).

Instead of rendering media inside a single monolithic process, Ginga-NCL splits the work into two independent pieces communicating over an **MQTT broker**:

- **The Engine** (Go) parses NCL documents, runs every event state machine, link, timer, and NCLua script, and applies live editing commands.
- **The Player** (browser page) renders the TV screen (the *Base device*). It obeys commands from the Engine and reports back only what the Engine cannot predict: natural media ends, key presses, and when video frames actually appear on screen.
- **The Multimodal component** (Python, optional) senses viewer gestures or voice commands and publishes recognition events to the broker.

> **Prefer a visual tour first?** Open the interactive [Visual Overview (EN)](overview.html ':ignore') or [Visão Geral Visual (PT-BR)](overview.pt-br.html ':ignore').

---

## Goals

Ginga-NCL is built to run in two operating modes using the **exact same Engine and Player binaries**:

1. **Inside the TV 3.0 Application-oriented Platform (AoP).** Ginga-NCL runs alongside Ginga-HTML5 as the platform's NCL presentation engine, following the platform's MQTT topics to know which app is active and where to fetch it.
2. **Standalone.** The same containers run on a developer machine or test rig without an AoP. A lightweight **Launcher** stands in for the AoP by hosting app bundles and publishing the active-app topics. Neither the Engine nor the Player knows which mode it is running in.

### Quality goals

| Priority | Quality goal | What it means in practice | Details |
|---|---|---|---|
| 1 | **Norm conformance** | Every runtime and parser behaviour follows ABNT NBR 25608:2025 Annex A (NCL 4.0) and Annex D (NCLua). Where the norm is silent, our reading is pinned by an executable conformance test citing the clause. | [10. Quality](10-quality.md), [NCL Semantics](ncl-semantics.md) |
| 2 | **Synchronisation accuracy** | Events follow what the viewer actually sees on screen (A.3.9 p.127), not merely when the Engine sent a command. Every participant's timing can be measured on one shared clock. | [10. Quality](10-quality.md), [Measurement](measurement.md) |

---

## How to read these docs

This documentation follows the **arc42** structure with C4-style Mermaid diagrams, plus three reference chapters (*Wire Contract*, *NCL Semantics*, and *Measurement*). Pick the path that matches what you need:

| If you are… | Start with |
|---|---|
| **New to the project** | [Visual Overview](overview.html ':ignore') → [3. Context](03-context.md) → [5. Building Blocks](05-building-blocks.md) → [6. Runtime](06-runtime.md) |
| **Contributing code** | [5. Building Blocks](05-building-blocks.md) (boundaries & import rules) → [8. Concepts](08-concepts.md) → [9. Decisions](09-decisions.md) |
| **Building or debugging a Player** | [3. Context](03-context.md) → [Wire Contract](wire-contract.md) → [5. Building Blocks §Player](05-building-blocks.md#player) → [6. Runtime](06-runtime.md) |
| **Integrating with TV 3.0 / AoP** | [2. Constraints](02-constraints.md) → [3. Context](03-context.md) → [7. Deployment](07-deployment.md) → [Wire Contract](wire-contract.md) |
| **Reviewing the research / dissertation** | [4. Solution Strategy](04-solution-strategy.md) → [9. Decisions](09-decisions.md) → [10. Quality](10-quality.md) → [Measurement](measurement.md) → [NCL Semantics](ncl-semantics.md) |

### Conventions used across chapters

- **Terminology** follows the [Glossary](../reference/glossary.md) (`GLOSSARY.md`).
- **Norm citations** look like `A.3.9 p.127` (ABNT NBR 25608:2025 Annex A) or `D.5.5 p.385` (Annex D for NCLua), readable in full via the [ABNT Norm Index](../norm/INDEX.md).
- **Architectural decisions** live in `docs/adr/` and are indexed in [9. Decisions](09-decisions.md).

---

## Chapter index

| # | Chapter | What you will find |
|---|---|---|
| 1 | **Overview** *(this page)* | System summary, goals, reading paths |
| 2 | [Constraints](02-constraints.md) | Norm requirements, TV 3.0 platform conventions, technical constraints |
| 3 | [Context](03-context.md) | System boundaries and neighbours in AoP and standalone modes |
| 4 | [Solution Strategy](04-solution-strategy.md) | Core architectural choices and why each one was made |
| 5 | [Building Blocks](05-building-blocks.md) | Containers, Engine internals (Kernel, Shell, Parser), Player, Launcher, code map, and import rules |
| 6 | [Runtime](06-runtime.md) | End-to-end sequence diagrams for interactive TV scenarios |
| 7 | [Deployment](07-deployment.md) | Docker Compose topologies, configuration, and CI setup |
| 8 | [Concepts](08-concepts.md) | Cross-cutting rules: event Origin, addressing paths, MQTT retain rules, concurrency, and trust |
| 9 | [Decisions](09-decisions.md) | Index of Architecture Decision Records (ADRs) and ADR criteria |
| 10 | [Quality](10-quality.md) | Quality scenarios and how conformance and synchronisation are verified |
| 11 | [Risks & Limitations](11-risks.md) | Technical risks, open design questions, designed-around seams, and current capability gaps |
| — | [Wire Contract](wire-contract.md) | Complete MQTT topic, payload, publish order, and delivery reference |
| — | [NCL Semantics](ncl-semantics.md) | Event state machines, composites, links, content time, preparation, switches, reuse, and editing |
| — | [Measurement](measurement.md) | Metrics, end-to-end latency segments, Kernel benchmarks, and baselines |
