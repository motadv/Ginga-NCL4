# The whole system runs from Docker Compose and builds and rebuilds offline

## Context

Demos travel to venues without reliable internet. The constraint is invisible in the code: a dependency or build step that needs the network at build time breaks it without a test failing.

## Decision

The broker, the Engine, the Player, the Launcher and the recognizers run as one Docker Compose stack, started with `docker compose up` on a machine that has only Docker installed. The stack must build, run and be **rebuilt after edits** with no network. One online build warms Docker's layer cache (Go modules, npm packages, base images), and every later rebuild works from that cache. Nothing is vendored into the repository: no `vendor/` and no `node_modules`.

## Options

- Vendoring dependencies. Rejected: it bloats the repository and goes stale.
- A registry mirror at the venue. Rejected: it needs setup the demo cannot count on.

## Consequences

A new dependency or build step is checked against an offline rebuild before it lands.

Carried forward from the original record; no deciding ticket.
