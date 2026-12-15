# A Gradual attribution is a value worked out from time, so only its start and its end are Reactions

## Context

A set with `duration` changes a property's value over that period, linearly or in steps of `by` (A.3.14 pp.141–142), and its attribution event stays occurring until the change completes (A.3.9 p.128, A.4.2.6 p.182). The value is NCL state: a Link's assessment or an NCLua read made halfway must see the value halfway. Yet the Kernel runs one Reaction per input ([one-ordered-reaction](one-ordered-reaction.md)), and a change applied a little at a time would mean a Reaction, and a wire message, for every step.

## Decision

- **The value is a function of time.** A Gradual attribution is held in the runtime model as a value object (start value, end value, start instant, duration, step, and its progress while paused), a form of Ruled value beside a fixed one. Any read works it out at the Reaction's "now", as Content time works out a playhead rather than ticking it ([kernel-and-shell](kernel-and-shell.md)). Only its start and its end are Reactions.
- **Presentation control owns the value.** Duration and step are parameters of the attribution's start instruction (A.4.2.6), so applying the set starts the event and stores the changing value in one A.22 step, and raises a Domain event saying so. It freezes the value on a pause, continues it on a resume, and keeps the value reached on a stop or abort, whether the action names the attribution event or cascades from its media's presentation (A.4.2.2–A.4.2.5). A start on an attribution already occurring is no Legal transition and changes nothing.
- **The Gradual attributions module owns the time.** It hears those Domain events, keeps one due end per running change, and when it comes due sends *End gradual attribution*, a Request to an owner; Presentation control fixes the end value and applies `stops` with Origin Timed.
- **The wire carries the change, not its steps.** One SET carries the change, resolved like every other value ([per-node-topics](per-node-topics.md)): start and end values, start instant, duration and step. The Player draws it on its own frames. The retained value holds the change while it runs and the plain value once it ends, so a Player that joins mid-change picks it up. A pause, stop, abort or end sends the value reached; a resume sends the change again from there.
- **A Remote device's copy is changed and ended by its device.** The copy's set carries the change, and the device's report of its end moves the copy's attribution event ([multi-device](multi-device.md)); no due end runs for it in the Engine.
- **Only numbers, colours, and List properties made of them change gradually**, by their Property rule. Mixed units resolve to pixels against the region; colours change per channel, List properties per member; `by` is a step in the target's unit. Any other set with `duration` is instant, with a warning Diagnostic.

## Options

- A Reaction per step, writing each intermediate value: hundreds of Reactions per second through one ordered reaction, and the wire floods.
- Display only, the Engine storing the final value at once: a read halfway sees a value the screen has not reached, so the Engine and the screen disagree on the document's state.
- The Gradual attributions module holding the value, Presentation control's reads asking it: every read crosses modules, and a Ruled value no longer says the property's value alone.
- Presentation control keeping the due end: a wait is not a rule of Table A.22, which [kernel-and-shell](kernel-and-shell.md) keeps out of the aggregate.
- Content time owning the change: its clock is a media's playback, which a Gradual attribution does not follow; a seek never moves it.
- A second set retargeting the running change: an extra `stops` the author never wrote, where A.22 has no start from occurring.

## Consequences

The Engine and the Player work out the same function of time apart, so clock skew shows as the same timing error [main-player-timing](main-player-timing.md) accepts. A Scenario that checks a value in between must watch the screen, since no wire message carries one.

Decided in [#307](https://github.com/motadv/NCL4/issues/307). Norm: A.3.9 p.128, A.3.14 pp.141–142, A.4.2.1–A.4.2.6 pp.179–182, A.4.5 p.188.
