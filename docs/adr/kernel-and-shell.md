# The Engine is a Kernel inside a Shell: plain-data state, net-change outputs, one synchronous port, and the Shell owns all time

## Context

The Engine mixed NCL semantics with I/O, locks and wall-clock timers, which made it hard to test, snapshot or time exactly. Other decisions depend on where the boundary is: the wire, editing, NCLua and measurement.

## Decision

- **Kernel:** `Step(state, input) → (state, outputs)`. No I/O, no clock, no lock. **Shell:** one goroutine and one inbox that does all I/O and carries out each step's outputs in order, the broker first, then the Imperative players. The one ordered reaction stands ([one-ordered-reaction](one-ordered-reaction.md)).
- **State is three plain-data values:** the kept document, the presented document and the runtime model. An edit makes new documents and never changes the old ones. Each Kernel call works on its own copy of the State, so the State it was given never changes. The call runs in a Reaction session over that copy, which holds everything that lasts only for the call and is never part of the State.
- **Outputs are the net change for the Players.** Every transition still happens and Links still fire, but a stop then start of one instance goes out as a restart.
- **The Kernel's one synchronous call is an assessment**, a query port the Shell's Imperative player host answers within a bound ([nclua](nclua.md)). Everything else from outside is an input.
- **The Shell owns all time.** The Kernel takes `AdvanceTo(t)` and returns the next due time. The Shell wakes at it, never on a tick, so a wait runs **never early and late by at most the timer jitter**. A timer step's "now" is its due time, so lateness does not accumulate. Content edges are positions on the playhead, not stored due times, so pause, hold and seek only move the playhead. A script's `event.timer` is the Shell's.
- **Kernel modules own their part of the state** and never call each other. Presentation control is the aggregate of Table A.22: the only module that changes an Event's state, holding just what A.22 needs. A feature that is not A.22, such as a wait on the Player or what was last published, lives in the module that owns that job and asks Presentation control for transitions; the modules meet in the reaction.
- **Modules meet through three kinds of message, and each message one Kernel module sends another declares which it is.** A **Domain event** states a fact about what its module owns and never says what a listener should do. A **Request to an owner** asks the module that owns a job to do it. An **Answer** replies to the module that asked. Presentation control publishes Domain events at five levels, each at the moment it becomes true: an **action** (an action is instructed on a node; a composite's action is derived from its children; an instructed action's cascade ended), a **transition** (Transitioned), a **Presentation instance** (its Main event chosen; an instance started, paused, resumed or ended; a released start settled), a **property** (a node's property value changed), and the **lifecycle** of the application and the document (application started or finished, document started or stopped, the structure revised). The lifecycle follows the norm's two lifetimes: the settings node's `application` group persists until the application is finished (A.3.5, Table A.17, p.112), and `stopDocument` may stop a document without ending the application (A.3.22.2, p.172). Each listener turns a Domain event into its own work, so what a context's stop means to its Links is decided in Links. Other modules publish their own facts directly to whoever needs them without routing through Presentation control; for example, Display hold notifies Content time directly when it holds or releases a playhead.
- **Addressing is part of the Kernel's read-only views, not a module.** One walk turns every input that names a node and an interface (a bind, a `set`'s `$` value, an editing command, an NCLua post) into its Addressed anchor. Every module reads through it with the current Switch resolution; only Presentation control addresses by acting, freezing a resolution on a start. A request between modules carries an Address, the Composition path and interface name, and the module that handles it addresses it then. So in `seq: start sw.sp; pause sw.sp`, the pause finds the member the start froze.
- **Parts that talk to another participant sit in the Shell**, such as the broker adapter; parts that decide NCL semantics sit in the Kernel, such as the Context Manager.

## Options

- Actors or a process per object: they break the one ordered reaction.
- A locked mutable Engine, as before: it cannot be stepped, snapshotted or driven by a test clock.
- Tick-based time: it wakes with nothing due and rounds every wait.
- Addressing as a Kernel module: modules never call each other, so a `$` read in the middle of a Link would become a request answered too late.
- Addressing a request when it is emitted: the `seq`'s pause above would read the switch before the start froze it.
- Non-A.22 features as types inside Presentation control: tidier files, but one module still holds every feature and the duplicates with Output stay.
- Presentation control telling each listener what a transition means to it (`links-held`, `content-paused`, `keys-forgotten`): the aggregate then knows every module's job.
- A fact for a context's pause ending (*Pause ended*): it names what one listener holds across a pause, so the aggregate knows that listener's job.
- One action fact with an `instructed` flag: it means the same as a separate derived fact, but renames *Action instructed*.
- Every fact as a Transitioned: an action's facts come before its cascade and a Presentation instance's during the transition, so a Transitioned arrives too late for both, and it cannot tell an instructed stop from a derived one.
- One "presented" and one "stopped" event: a restart would reset the `application` group, which the norm keeps until the application is finished.
- Merging Content time into Presentation control: the media clock is not a rule of Table A.22, and the two meet only through requests, Domain events and a read through the views.

## Consequences

Plain data keeps debugging, snapshots, restart and tune-in possible but does not deliver them. Memory cost is measured once built. The Kernel is driven alone by Conformance cases and Benchmarks, and the Shell stamps each input in one place ([measurement](../architecture/measurement.md)).

Decided in [Choose the Engine's internal structure](https://github.com/motadv/NCL4/issues/429), Addressing in [Choose which Kernel module does Addressing](https://github.com/motadv/NCL4/issues/470), the copy per call in [#666](https://github.com/motadv/NCL4/issues/666), Presentation control as the A.22 aggregate in [#697](https://github.com/motadv/NCL4/issues/697), the Reaction session in [#728](https://github.com/motadv/NCL4/issues/728), and the kinds of message and Presentation control's Domain events in [#729](https://github.com/motadv/NCL4/issues/729).
