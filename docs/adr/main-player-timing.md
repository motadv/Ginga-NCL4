# The Engine keeps each media's content position, and the Player decides when it runs

## Context

A presentation Event goes to occurring "when the display of its information units begins" (A.3.9 p.127), and `begin` and `end` are positions in the content shown (A.3.6 pp.117–118). So the Engine's state must follow what the viewer sees, yet the Engine does not render ([engine-and-peripherals](engine-and-peripherals.md)).

## Decision

The work is split: the Engine decides *where* the content is, and the Player decides *when* it starts to move.

- **One Player per service** presents the Base device. It is present while its retained Display record is, which its Last Will clears. Running two is unsupported. A Remote device's copies follow their own device's reports, never the Player's ([multi-device](multi-device.md)).
- **A commanded start waits for the display.** While the Player is there, a media start leaves the Event sleeping as a Pending start, and the Player's "display began" report completes it, in one reaction. A bounded backstop starts it on the Engine's clock with a warning if no report comes. With no Player, or for composites and the settings node, nothing waits.
- **The position is the author's, the timing is the screen's.** At each discontinuity (start, seek, resume) the Engine classifies anchors from the authored position, so a report never makes an anchor fire a `starts` the author did not write (A.4.2.1, A.4.2.11). It then times its waits from the content the Player reports shown, so an `end` fires when the screen reaches it.
- **A setting says whether a Player is expected.** With a Player expected, the Engine starts the body only once the Display record is there. Without one (Go tests, the CLI), it runs on its own clock.

## Options

- The Engine timing from its own START Command: every anchor ran 250–350 ms ahead of the screen.
- Moving the playhead to the reported position and arming again: it re-classifies anchors and fires `starts` the author did not write.
- Anchor edges reported by the Player: every Player would need to know the document.
- Secondary Players rendering the same scene: the norm has no place for them (A.3.20), and the claim served only them ([Choose how the norm's multi-device model maps onto the system](https://github.com/motadv/NCL4/issues/460)).

## Consequences

Every start costs a round trip to the Player, accepted for fidelity. The wire carries the report ([per-node-topics](per-node-topics.md)). The Engine's clock is the Shell's ([kernel-and-shell](kernel-and-shell.md)). The Engine and Player clocks are assumed to agree (same host or NTP), and skew shows directly as timing error.

Norm: A.3.6 pp.117–118, A.3.9 p.127, A.4.2.1 pp.179–180, A.4.2.11.
