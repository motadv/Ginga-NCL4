# The Parser is a staged pipeline that outputs a bound document and does no I/O

## Context

Diagnostics lacked positions, an out-of-profile element hid later checks, and runtime code lived beside the typed decode structs in one package. The Kernel needs a document it can address without re-reading text.

## Decision

The Parser is a pipeline, each stage with one input and one output:

`text → syntax tree → grammar check → tree rules → binding → bound document → bound rules`

- **No I/O.** It reads only through one "text at this path" source that the Shell's Bundle loader supplies, for a folder, a base URL or an In-memory bundle. Imports are read eagerly, so the whole Document graph is known up front.
- **The syntax tree is generic** and carries `path:line:col` on every element and attribute.
- **Binding turns every id reference into a pointer** to the element it names, giving the typed **bound document**, the only typed model. Addressing, Switch resolution and device and user copying stay in the Kernel, so the Parser is a pure function of the bundle.
- **Every error across the Document graph is collected**, with per-element recovery, each with a position and a rule entry for the author.
- **A profile filters the grammar**; elements outside it are bound and reported as errors.
- **An edit's fragment runs the same stages.** The Shell parses it, and the Kernel checks and binds it against a copy of the presented document ([editing](editing.md)).

## Options

- Typed decode structs per element: no positions without a custom decoder per type, and the rules would live in the structs.
- Skipping out-of-profile elements: later checks report false errors.

## Consequences

The Kernel depends on the bound-document types and imports the Parser only to check an edit. Where the grammar is data and how it is checked is one module's concern, kept in its code.

Decided in [Choose the Parser's layering](https://github.com/motadv/NCL4/issues/430).
