# 9. Decisions

Architecture Decision Records (ADRs) live in `docs/adr/`. This chapter explains **when a choice earns an ADR** and indexes the standing set. For how these decisions fit together structurally, see [4. Solution Strategy](04-solution-strategy.md).

---

## What makes a decision an ADR

We keep the ADR set deliberately small and high-signal. A choice becomes an ADR only if it passes **all four tests**:

1. **Hard to reverse** once built on.
2. **Surprising without context** to a future reader or contributor.
3. **A real trade-off** with viable alternatives weighed.
4. **Cross-cutting** — constrains more than one component, Kernel module, or the wire contract.

### Maintenance rules

- **Always current:** Each ADR describes the *current* decision in place; git history keeps superseded versions.
- **Norm readings belong in tests:** An interpretation of an ambiguous ABNT clause goes into the Conformance case that pins it, unless it also passes all four tests above.
- **Explicit changes only:** Standing ADRs are changed only through an explicit decision, never silently contradicted by an implementation change.

---

## Standing ADRs

| ADR | Summary of decision | Scope |
|---|---|---|
| [engine-and-peripherals](../adr/engine-and-peripherals.md) | Split formatter into an Engine and thin peripherals over MQTT; only the Engine executes NCL state machines. | System |
| [offline-compose](../adr/offline-compose.md) | Run the entire stack via Docker Compose, building and rebuilding offline from a warm cache. | Deployment |
| [tv30-app-state](../adr/tv30-app-state.md) | Follow the TV 3.0 platform's `currentApp`/`path` topics in all modes; use a Launcher as AoP stand-in when standalone. | System, wire |
| [kernel-and-shell](../adr/kernel-and-shell.md) | Structure the Engine as a pure, clockless Kernel inside an imperative Shell with plain-data state and net-change outputs. | Kernel, Shell |
| [parser-pipeline](../adr/parser-pipeline.md) | Build the Parser as a staged, I/O-free pipeline producing a typed bound document and collecting all diagnostics. | Parser |
| [one-ordered-reaction](../adr/one-ordered-reaction.md) | Run each event transition through a single deterministic, depth-first reaction driven by an explicit Reaction table. | Kernel |
| [main-player-timing](../adr/main-player-timing.md) | Engine tracks authored content position; Player reports actual screen timing; Display hold reconciles both. | Content time, Player |
| [per-node-topics](../adr/per-node-topics.md) | Project document state onto WTVDI per-node topics with resolved typed JSON values and Engine-owned Focus. | Wire |
| [nclua](../adr/nclua.md) | Embed NCLua in the Shell via `gopher-lua` with one synchronous A.4.5 assessment port; proxy canvas drawing directly to the Player. | NCLua |
| [editing](../adr/editing.md) | Accept D.5.6 live editing commands on `{doc}/edit` and apply them as immutable kept/presented document updates. | Editing, wire |
| [multi-device](../adr/multi-device.md) | Replicate nodes placed on remote device classes once per device and publish copies as ordinary wire nodes. | Multi-device, wire |
| [nested-ncl-documents](../adr/nested-ncl-documents.md) | Execute embedded NCL documents as nested Kernel states stepped synchronously inside the parent's Reaction. | Kernel, wire |
| [void](../adr/void.md) | Treat dangling references as reaching Void rather than failing silently; removals delete only what they explicitly name. | Parser, Kernel, editing, wire |
| [diagnostics](../adr/diagnostics.md) | Use one structured Diagnostic shape from a closed catalog of Codes, logged by severity and attached to Metrics. | Kernel, Parser, Shell |
| [gradual-attribution](../adr/gradual-attribution.md) | Hold a set with `duration` as a value worked out from time, so only its start and end are Reactions; the wire carries the change and the Player draws it. | Kernel, wire, Player |
