# The wire is a per-node projection of the document model, with resolved typed values and Engine-owned Focus

## Context

More than the Player reads the wire: an add-on or probe can subscribe and follow the execution. The first contract sent scene snapshots and command verbs with a `path` in every payload, which no other reader could follow node by node. WTVDI 2025's platform already publishes per-node topics.

## Decision

**The broker carries a projection of the document model, as WTVDI 2025's per-node topics.** The node or interface is the topic path, one level per composition. Each Event has retained `state` and `occurrences` and transient `actionNotification` and `eventNotification`. A property's value is retained state on its interface. The reference for each topic is [wire-contract](../architecture/wire-contract.md).

- **The Engine is authoritative.** A live Player obeys `actionNotification` and reports back on `eventNotification`, plus a display notification for what the Engine times from ([main-player-timing](main-player-timing.md)). A Player never navigates, resolves or defaults.
- **Payloads are resolved and typed.** Every value is the Engine's view of the object, never NCL syntax a reader would parse again: numbers, booleans, geometry as an exact `{fraction, px}` pair relative to the screen, and a MIME type the Engine chooses. Every name the Engine sends carries the Property rule's default, so a Player holds no norm default. Where the norm gives a name no default, the Property rule holds the Engine's choice: a media's text is drawn in the resident Noto Sans at 22px, `normal` style, variant and weight, `black`, with no style sheet (#350).
- **Preparation is visible.** A media start always runs its preparation first, and the Engine publishes it, so Links on preparation and the Player's buffering behave the same whether or not the author asked to prepare.
- **Focus and Key control belong to the Engine.** The Player reports every key press and release and draws the highlight it is told to draw. It knows no `focusIndex`. Control passes by Selection, BACK and `application.currentKeyMaster`, and a key's release goes to whoever received its press.
- **The Transition effects the Engine resolves travel as values**, and the Player draws them on content time.
- **A Gradual attribution travels as one value describing the change**, which the Player draws on its own frames, never as a stream of steps ([gradual-attribution](gradual-attribution.md)).
- **The Engine publishes its own timings** as one Span per Reaction on a non-retained `metrics` topic, enabled by a setting and off in production ([measurement](../architecture/measurement.md)).
- **Edits stay on one `{doc}/edit` topic** with a result topic ([editing](editing.md)), and the node tree shows their effects.
- **No contract version** until a working version exists.

## Options

- Scene snapshots and command verbs (the first contract): a reader must parse a second vocabulary.
- One resolved record per media: kept as the fallback if broker load proves too high ([Measure the per-node wire's load](https://github.com/motadv/NCL4/issues/455)).
- The Player navigating with browser focus: it binds every Player to the browser and moves navigation rules out of the Engine.
- Per-node edit topics or writable retained state: MQTT orders per topic only, and two writers on a topic break the Engine's authority.

## Consequences

A document opening publishes a burst of about one message per property per media. A Player that joins mid-programme does not catch up yet. A key press travels to the Engine and back before the highlight moves, accepted on a local broker. Topic golden files in `wire` pin the names, so Go, the Player and the Scenario harness test one contract.

Decided in [Choose where the Wire contract is headed](https://github.com/motadv/NCL4/issues/444); the Span in [Choose what the Engine measures about itself](https://github.com/motadv/NCL4/issues/458).

Norm: A.3.4, A.3.7 Table A.21, A.3.13 pp.140–141, A.3.14 pp.141–142, A.3.15 pp.142–144, A.4.2.10 pp.183–184.
