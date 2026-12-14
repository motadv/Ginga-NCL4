# Every event transition gets one ordered, depth-first reaction

## Context

The norm requires that an instruction precede the transition it causes (A.4.1 p.177), and gives no order among the effects of one transition. Links, derivation and the wire all read those effects, so the order shapes the whole Kernel.

## Decision

Every instruction, timer and report applies its action through one gate. If the action causes a transition, the gate runs its reaction, and the reaction never applies its own event. Derivation, Link actions and repeat restarts all go back through the gate, so no transition is applied without its reaction.

A reaction has a fixed shape, which is the project's choice:
1. The gate changes the state machine and raises one `Applied` request of its own. When `Applied` returns to Presentation control it releases the Switch choice, so `onEnd A → start A` re-evaluates the Switch; it ends the parent's pause and publishes the derived action when the transition derives a paused parent out of paused; it moves the Reuse group's followers; and it raises `TransitionRecorded` with the A.22 facts. The composer records those facts in the Reaction; Output separately builds the wire entry. Then it raises one `Transitioned` request, knowing no other module, and a `TransitionDone` request that lowers the Reaction's depth and raises `Settled` once nothing is left running.
2. The Reaction table names who hears `Transitioned` and in what order, and Presentation control's derivation is the last of them, so `onEnd B → start C` between siblings keeps their context occurring instead of notifying a spurious `onEnd` and `onBegin` on it.
3. The composer opens each input or timer Reaction, records its Cause, Work and Diagnostics, and seals its batch after the follow-ups finish. Inputs and elapsed timer requests reach their owning modules directly through the table. Output combines its wire entries and messages at the batch seal, so the wire follows transition order whoever listened first: `onBegin A → start B` never sends `START B` before `START A`.

Presentation control's other Domain events ([kernel-and-shell](kernel-and-shell.md)) keep the moments their facts become true. An action's instruction is published before its cascade moves any child, so Links set a context's work aside before its members' stops can fire them, and its end after the cascade. A derived action is published when it is decided: for a paused context, in the child's `Applied`, before the child's `Transitioned`; for any other composite, in the derivation step. A Presentation instance's start, pause, resume or end is published while the transition is applied, before `Applied`, so Content time's clock is current when Presentation control reads it to finish the transition.

Reactions are **depth-first and interleaved**: the composer runs everything a module raises, to the end, before the next module in the row hears the request, so a transition caused by a Link action runs its whole reaction before the next Link is looked at. Each Link's condition sees everything earlier Links caused. The composer is the only code that calls a module. A composite moves only by derivation, except abort, which transitions the composite first and then its members.

## Options

- Queued (breadth-first) reactions, as Ginga-NCL 0.13.6: derivation-last would have to queue behind them.
- Snapshot evaluation of sibling Links, as ginga 1.0: no more correct by the norm.
- Presentation control calling each listener itself between its own steps: the order holds, but the module that applies A.22 then knows every other module.

Portable documents should not depend on the order among Links fired by one transition.

## Consequences

Components that run code during a reaction, such as NCLua, must answer synchronously or enter as a new input ([nclua](nclua.md)). The order is held by Conformance cases.

Stands from [Choose the Engine's internal structure](https://github.com/motadv/NCL4/issues/429); the shape around one `Transitioned` request from [#697](https://github.com/motadv/NCL4/issues/697); the two-phase `Applied`/`TransitionDone` reaction from [#710](https://github.com/motadv/NCL4/issues/710). The composer-owned record and owner input rows follow [#715](https://github.com/motadv/NCL4/issues/715). Norm: A.4.1 p.177, A.4.4 pp.186–187; research in `docs/research/link-evaluation-order.md`.
