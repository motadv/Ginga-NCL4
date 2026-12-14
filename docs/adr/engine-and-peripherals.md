# The formatter is split into an Engine and peripherals over MQTT, and the Engine alone runs the NCL state machines

## Context

The norm describes one formatter that loads media players and drives their objects' event state machines (A.4.1 p.177). Demos and the dissertation's evaluation need the parts to be replaceable and observable, so the formatter is split across processes.

## Decision

The system is an **Engine**, a **Player** and one recognizer per input modality, and they talk only through an MQTT broker. The Engine alone parses the document, runs every Event state machine and evaluates Links. The Player renders what it is commanded, and a recognizer reports what it sensed. Neither knows the document, so either can be replaced without touching NCL semantics. Every participant is observable through the broker.

A peripheral reports only what the Engine cannot predict: a natural end, a key press, a recognition. The Engine never echoes a command, because an echo would fire the transition's Links a second time and loop stop/start feedback through the broker.

Every transition carries its **Origin**: Commanded (the Engine instructed it), Timed (the Engine's clock caused it) or Reported (a peripheral told the Engine). Reported is never folded into Timed. A late report would otherwise stop a newer presentation, and a natural end would look like a commanded stop on the wire.

## Options

- One process with the Player linked in. Rejected: the Player could not be replaced, and a probe could not observe the exchange.
- The Player running its own copy of document logic. Rejected: two copies of NCL semantics would disagree.

## Consequences

Every exchange crosses the broker, so latency between participants is part of the system and is measured ([per-node-topics](per-node-topics.md)). The Engine's inside is described in [kernel-and-shell](kernel-and-shell.md).

Decided in [Choose the system-level decomposition](https://github.com/motadv/NCL4/issues/428). Norm: A.4.1 p.177.
