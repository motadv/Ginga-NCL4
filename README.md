# NCL-TV30

> An **NCL 4.0** execution engine for the Brazilian TV 3.0 (Ginga) Application-oriented Platform (AoP).

NCL-TV30 parses, validates, executes, and renders applications written in the Nested Context Language (NCL) 4.0 — the declarative XML language defined in **ABNT NBR 25608:2025 (Annex A — NCL 4.0, Annex D — NCLua)**. It splits execution into a Go **Engine**, a browser **Player**, a **Launcher**, and an opt-in **Multimodal** hand-pose recognizer communicating over MQTT.

---

## Quick Start

You need only `git`, Docker with the Compose plugin, and `make`; everything builds and runs in containers. `make e2e` is the one exception: it also needs Node 24 and Google Chrome on the host.

```bash
make up                     # build and start broker + engine + player + launcher
```

Then open:
- **Player:** `http://localhost:7855/` (instrumented debug view: `http://localhost:7855/debug.html`)
- **Launcher** (switch apps live): `http://localhost:7858/`

### Core Commands

Run `make` with no arguments to see every target:

```bash
make up                     # standalone stack (APP=demo, CAMERA=1|debug, TV30=1)
make down                   # stop everything: the stack, the camera, the docs
make check                  # fast guardrail: Go, Player, Launcher, Conformance, Scenario files
make e2e                    # Playwright E2E scenarios on the host (WATCH=1, ONLY=<id>, PACE=normal)
make docs                   # browse docs/ at http://localhost:7860/
```

For validating NCL files without a broker (`scripts/parse`), benchmarks (`scripts/bench`), and component CLIs, see [docs/guides/commands.md](docs/guides/commands.md).

---

## Documentation

Run `make docs` to browse the documentation locally in your browser at `http://localhost:7860/`, with search and rendered Mermaid diagrams.

Key entry points:
- **[docs/README.md](docs/README.md)** — Documentation hub
- **[docs/architecture/README.md](docs/architecture/README.md)** — System architecture (arc42), [Wire contract](docs/architecture/wire-contract.md), [NCL semantics](docs/architecture/ncl-semantics.md), and visual overviews ([EN](docs/architecture/overview.html) / [PT-BR](docs/architecture/overview.pt-br.html))
- **[docs/guides/pipeline.md](docs/guides/pipeline.md)** — Docker build, standalone vs TV 3.0 integrated mode, offline warm-up, and camera setup
- **[docs/guides/testing.md](docs/guides/testing.md)** — Fast checks, norm Conformance cases, E2E scenarios, and benchmarks
- **[docs/ncl-rules.md](docs/ncl-rules.md)** — Generated parser grammar and validation rules
- **[GLOSSARY.md](GLOSSARY.md)** — Project domain glossary
- **[CODING_STANDARDS.md](CODING_STANDARDS.md)** — Code review standards

---

## Repository Layout

```text
NCL4/
├── Makefile                 # Thin aliases over Compose; `make` lists them
├── docker-compose.yml       # Standalone stack (broker, engine, player, launcher, opt-in multimodal)
├── docker-compose.tv30.yml  # Integrated override: the Engine inside the TV 3.0 testbed (ginga_net)
├── .env.example             # Shared config: active APP, identifiers, host ports (copied to .env)
├── GLOSSARY.md              # Project terminology
├── CODING_STANDARDS.md      # Code review standards
├── engine/                  # Go NCL4 engine
│   ├── cmd/                 #   ncl-engine, ncl-parse, ncl-paths
│   ├── ncl/                 #   Parser, grammar, bound rules, document model, diagnostics
│   ├── kernel/              #   Pure, deterministic NCL reaction engine
│   ├── shell/               #   Broker, timers, bundle loader, NCLua host, supervisor
│   ├── wire/                #   MQTT topic & payload contract
│   ├── structure/           #   Import-boundary checker (enforced by make check)
│   ├── conformance/         #   Conformance test runner
│   └── bench/               #   Kernel micro-benchmarks, Baseline & run outputs
├── player/                  # Browser media player (HTML + JS, bundled by esbuild)
├── platform/                # Local stand-ins for the TV 3.0 receiver platform
│   ├── broker/              #   Mosquitto configuration & topic notes
│   ├── launcher/            #   App bundle host & MQTT launcher (ncl-launch)
│   └── multimodal/          #   Hand-pose recognizer (Python + MediaPipe)
├── ncl-applications/        # Runnable NCL demo applications
├── conformance/             # ABNT NBR 25608:2025 conformance cases
├── e2e/                     # Playwright end-to-end scenarios & harness
├── scripts/                 # Executable helpers (stack, check, e2e, bench, parse, docs-gen) and tool images
└── docs/                    # Guides, arc42 architecture, ADRs, and reference
```

---

## Contributing

1. The first `make` run enables the repository's git hooks and creates `.env` from `.env.example`.
2. Commits use a single-line message with a gitmoji prefix and no body.
3. Run `make check` before pushing (the pre-commit hook runs `scripts/docs-gen` and `make check` automatically).
4. Review applies [CODING_STANDARDS.md](CODING_STANDARDS.md).
