# Coding standards

Read during review. `make check` already enforces formatting, vet and the Go and Player test suites; these are the judgement calls it cannot make.

## Names

A name says what it holds. Variables, types and functions take intuitive names, drawn from the norm's wording where it has one (`docs/norm/INDEX.md`, `GLOSSARY.md`). When a change alters what a value means (an id becomes a composition path), every name that holds it changes with it.

## Comments

Names and the connections between them say what the code does. A comment is a single line giving the reason a piece of code is there, such as the norm section requiring it, when the code cannot show that reason itself.

## Structure

An NCL rule is a grammar row or a named tree or bound rule carrying its Annex A source; `docs/ncl-rules.md` is generated from them.

A diff that changes the rules table, or adds a message type between Kernel modules, names the issue or approval that allows it.

A Kernel module that needs another's work returns a request, and the Reaction table gets the row that delivers it.

A Domain event states a fact about what its module owns, in words no listener's job shapes, and is raised from the one place the module decides that fact.

## Decisions

A diff never edits an ADR; if it would contradict one or settle its open question, open an issue.

A diff that changes the Player wire contract in `docs/architecture/wire-contract.md`, changes what outside Players and probes read: its PR's Merge Danger names each wire change.

## Tests

A test builds its fixtures through the production code (NCL read and bound by `ncl/parser`, topics from `wire.Topics`) rather than restating its rules, so the test exercises what the Engine does and follows it when it changes.

A test of norm behaviour cites the norm clause it checks. A Conformance case's expectation changes only in a commit that names the decision allowing it.
