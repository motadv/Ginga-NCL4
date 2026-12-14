# NCL-TV30 Documentation

Welcome to the documentation for **NCL-TV30**, a distributed **NCL 4.0** execution engine for the Brazilian TV 3.0 (Ginga) Application-oriented Platform (AoP).

Run `make docs` from the repository root to browse these files locally at `http://localhost:7860/` (with full-text search and rendered Mermaid diagrams); `make down` stops it.

---

## Where to Start

| If you want to... | Read |
|---|---|
| Run the stack, E2E scenarios, or CLI tools | [Commands Reference](guides/commands.md) · [Docker Pipeline](guides/pipeline.md) |
| Understand the system visually | [Visual Overview (EN)](architecture/overview.html ':ignore') · [Visão Geral (PT-BR)](architecture/overview.pt-br.html ':ignore') |
| Dive into the full architecture (arc42) | [Architecture Overview](architecture/README.md) · [Building Blocks](architecture/05-building-blocks.md) · [Wire Contract](architecture/wire-contract.md) |
| Check how tests & conformance work | [Testing & Verification](guides/testing.md) · [10. Quality](architecture/10-quality.md) |
| Look up parser rules or terms | [NCL Validation Rules](ncl-rules.md) · [Glossary](reference/glossary.md) |
| Review architectural decisions | [Decisions Index](architecture/09-decisions.md) (`docs/adr/`) |

---

## Folder Map

```text
docs/
├── guides/         How-to guides (commands, Docker pipeline, testing, hand poses, standards)
├── architecture/   arc42 chapters, Wire contract, NCL semantics, Measurement, HTML overviews
├── adr/            Architecture Decision Records
└── reference/      Glossary (linked to root GLOSSARY.md)
```
