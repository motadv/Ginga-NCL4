# NCLua runs in the Shell's Imperative player host, driven through one synchronous A.4.5 port, and its canvas is a proxy the Player renders

## Context

A.4.5 (p.187) asks for an imperative player between a script and the formatter and says nothing about where it runs. A link that reads an NCLua property asks the script for the value during the reaction (p.188), and a script also draws through `canvas`, which the Engine, as a logic layer, should not rasterise.

## Decision

- **Lua runs inside the Engine, in the Imperative player host:** one Lua state per object on its own goroutine. This is the only place that can answer a Link's property query within the reaction ([one-ordered-reaction](one-ordered-reaction.md)).
- **The Kernel reaches it through one port** carrying the A.4.5 instructions (start, stop, pause, resume, abort with a label, set, `addEvent`/`removeEvent`) and one synchronous call, the assessment query, with an upper time limit. After it, the script's value is read, or the Event's RuntimeState value if none comes. No Kernel code reads or calls a Lua state.
- **Everything else is queued in both directions.** An event for the script is delivered after the reaction that caused it. A script's `event.post` enters as a fresh Reported input, never inside a reaction. A script hears every transition except its own. A handler has no time limit, as the norm gives none.
- **Only a script's posts are published**, on one non-retained topic per object for probes. The Engine never subscribes to it.
- **The canvas is a proxy.** Each `canvas` call becomes a drawing operation, or a read with a reply, between the host and the Player as **Canvas renderer**, through the broker adapter and bypassing the Kernel. The Player holds the pixels, so text is measured where it is drawn. The Kernel sizes the canvas from the Display record and passes the size with the start instruction. The document's pixels are shown 1:1, and fonts are the document's `<fontBase>`, falling back to the device's resident Noto Sans.

## Options

- A separate NCLua service on the broker: a broker round trip inside a Link's evaluation, or a cached answer, which A.4.5 forbids.
- Lua in the browser Player: one copy per Player under a different Lua, with the same query problem.
- The Engine rasterising canvas with a Go library: rendering in the logic layer, megabytes per frame, and fonts the Player may not have.
- Guessing a read's answer when no Player can give one: the Engine would invent rendering.

## Consequences

Moving Lua to a service or a remote device would change the host and leave the Kernel alone. A renderer that loses its canvases shows nothing until the next flush. The A.4.5 rules for anchors, properties and attribution are Conformance cases, since they bind any formatter.

Decided in [Choose the Engine's internal structure](https://github.com/motadv/NCL4/issues/429), and [Choose the Player service's place](https://github.com/motadv/NCL4/issues/459) for the font. Norm: A.4.5 pp.187–189; NBR 25608 10.8 Table 12, Annex D: D.3.2, D.4, D.5.
