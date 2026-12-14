# One Diagnostic shape from a closed list of Codes, logged by level and always on the Metric

The Kernel does no I/O, yet some inputs fail in ways the author has to see, such as a start through a switch with no member. Today the Engine prints about 70 `[ENGINE]` lines, each worded differently. They mix authoring mistakes, inputs the norm says to ignore, and the Engine's own faults. The Parser already reports `path:line:col: severity: message [see docs/ncl-rules.md#entry]` from norm-cited rules ([Choose the Parser's layering](https://github.com/motadv/NCL4/issues/430)).

**One Diagnostic type serves the Parser and the Kernel.** It lives in a leaf, data-only package, with these fields:
- `Code`;
- `Severity`;
- `Norm`, the citation;
- `Subject`: an element, or a Composition path and interface;
- `Source`: `path:line:col`, which the Kernel takes from the bound document and leaves empty for an input from outside it;
- `Message`;
- `Rule`, of type `diagnostic.Rule`: the grammar row's element, or the tree or bound rule, that raised it, empty where none did. Its `Entry()` gives the anchor its link names in `docs/ncl-rules.md`; an empty `Rule` links to its Code's entry instead.

The Kernel returns Diagnostics as one of a Reaction's outputs. So an author reads a run-time mistake in the same form as a parse error: `main.ncl:42:5: warn: path-ends-nowhere: sw.sp: switch "sw" has no member (A.3.10)`.

**Codes are a closed list.** Each Code is a constant with one row in a table: name, severity, norm citation. A Diagnostic's severity comes from its Code's row, not from where it is raised. A reference to a node or interface that names nothing has Warn Codes of its own, because it reaches Void ([void](void.md)); a reference to a connector, descriptor, region, rule or transition that names nothing stays an Error. Adding a Diagnostic means adding a reviewed row. The table is generated into the [Diagnostic codes](../ncl-rules.md#diagnostic-codes) section of `docs/ncl-rules.md`.

**Four `log/slog` levels:**

| Level | What | Raised by |
|---|---|---|
| Error | The system cannot do its job: a failed publish, an unreadable bundle, a malformed broker payload | the Shell |
| Warn | The document asked for something that cannot happen: `path-ends-nowhere`, `value-unreadable`, an uncaught NCLua error | the Kernel |
| Info | Milestones that happen a handful of times: a document loaded, the display began, an edit applied | the Shell |
| Debug | Correct behaviour explained, which can be frequent: a start ignored because the presentation is already occurring (Table A.22) | the Kernel |

**The Kernel never filters; the level filters only the log.** `ncl-engine` and `ncl-parse` take `--log-level`, with `NCL_LOG_LEVEL` as a fallback and `warn` as the default. Whatever the level, a Reaction's Metric carries every Warn Diagnostic in full and a count per Code of its Debug ones. That way a short Reaction can be told apart from one that did nothing, and a Metric reads the same at every log level. A Conformance case may expect a Diagnostic. Diagnostics never go to the Player.

Rejected:
- Silent failure. A switch with no matching rule leaves no trace.
- Only a count in the work record. The author needs the path and the reason.
- Free-text messages. They grow without bound and cannot be checked.
- Making the Engine's own faults opt-in. A failed publish is more serious than an authoring mistake.

Consequences: the first restructuring slice brings in the type, `slog` and the level flag. Each later slice sorts the `[ENGINE]` lines of the code it moves into Kernel Codes or Shell log lines. A rejected edit keeps its edit result (Table A.38), and its Diagnostics also go to the Metric.

Status: decided in [Choose which Kernel module does Addressing](https://github.com/motadv/NCL4/issues/470); the `Rule` field and the one generated Code table in [Diagnostics ADR: record the Rule field](https://github.com/motadv/NCL4/issues/576). Built in part: the type, the Code table with the Parser's Codes, `slog` and `--log-level`. The Kernel raises `path-ends-nowhere` and `value-unreadable` (#616), and the Metric carries them.

Norm: A.3.6, A.3.10, Table A.22, Table A.38.
