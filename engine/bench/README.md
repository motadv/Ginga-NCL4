# Benchmarks

The Benchmarks time one Reaction of the Kernel alone, through the Conformance driver, over document shapes built in code at N = 10, 50 and 200 ([measurement.md §Benchmarks](../../docs/architecture/measurement.md#benchmarks)). Their first Baseline, on today's Engine, is the restructuring's "before"; `engine/bench/baseline.txt` now holds the "after" on the Kernel ([measurement.md §Before and after](../../docs/architecture/measurement.md#before-and-after)).

The code is in `engine/bench`: `shapes.go` builds the shapes, and `bench_test.go` times them. `make check` compiles them and checks that each shape's Reaction reaches what it stresses, without timing anything.

## How a Reaction is timed

Each sub-benchmark loads its document and replays its setup once. Every Kernel call works on its own copy of the State ([kernel-and-shell ADR](../../docs/adr/kernel-and-shell.md)), so each iteration forks that session and times the Reaction on the fork. Forks are prepared 100 at a time with the timer stopped, as each stop and start of the timer pauses the whole program to read its allocations. The Reactions of a batch then run back to back, so the timing includes collecting their own garbage, as in the running Engine. `loading-media` times the load itself, so it still opens a session per iteration.

| Shape | The Reaction timed | Stresses |
|---|---|---|
| `links-on-one-key` | RED fires N Links, each starting its own media | the link index and condition checking |
| `media-in-one-reaction` | RED fires one Link whose start role binds N media | Presentation control and the net change |
| `one-among-many` | RED starts one media of N idle ones | the net change's cost of the media the Reaction leaves alone |
| `follow-up-chain` | RED starts m0, and each media's begin starts the next | the Kernel's internal queue |
| `nested-composites` | RED starts a context whose ports reach a media N contexts deep | composite derivation and Addressing |
| `seek-across-areas` | a set of `currentTime` moves a media into the last of its N areas | Content time |
| `loading-media` | the load, binding N media and N Links, and the body's start of the N media | the Parser and the Kernel start |
| `adding-a-link` | an `addLink` edit to `loading-media`'s document, running | Editing's re-check of the whole document, and the graft |
| `media-in-regions` | RED fires one Link whose start role binds N media, each placed by its own region two levels deep | Output's resolution of a media's properties through its region chain |

`follow-up-chain` at N=200 runs the whole chain. The committed Baseline times about half of it; the Engine still limits deeper Reactions ([#548](https://github.com/motadv/NCL4/issues/548)).

## Running them

```sh
scripts/bench                  # run, then compare with engine/bench/baseline.txt
scripts/bench --save-baseline  # the same, then overwrite engine/bench/baseline.txt with this run
scripts/bench --shape seek-across-areas  # only that shape (repeatable); only its profile and comparison
scripts/bench -count 10 -benchtime 2s   # any further flags go to go test
```

`--save-baseline` refuses `--shape`, as the Baseline names one commit for every shape. A full run takes about 4 minutes on mota-desktop, and one shape under a minute.

A full run writes `engine/bench/runs/latest/`; a `--shape` run writes `engine/bench/runs/latest-<shape>/`, so a shape check cannot overwrite the full run. A lock under `engine/bench/runs/` stops two runs at once. Each run overwrites its own directory, so nothing accumulates; to keep a run, copy it.

| File | Holds |
|---|---|
| `bench.txt` | The raw `go test -bench` output, 6 samples per Benchmark, tagged with `host`, `commit` and `dirty` |
| `cpu-<shape>.pprof` | That shape's CPU profile, all sizes |
| `bench.test` | The test binary the profiles were taken from |
| `baseline.txt` | With `--shape`, the Baseline's lines for the shapes run, which the comparison reads |

## Comparing with the Baseline

`engine/bench/baseline.txt` is a committed `bench.txt`. Only `--save-baseline` writes it, and committing it is a separate step: measure on a clean tree, so its `commit` names the code it timed.

Every run ends with [`benchstat`](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat), pinned in the script and fetched by `go run`, so nothing is installed. It compares time, bytes and allocations per Reaction with the Baseline. On another host it warns and compares only bytes and allocations, as timings from different machines don't compare. Nothing is gated: a moved figure is reported, never failed.

It is a diagnostic, not a check: run it for a performance question, not as part of an implementation task (see [AGENTS.md §Benchmarks](../../AGENTS.md#benchmarks)).

## Reading a profile

A `--shape` run's files are under `engine/bench/runs/latest-<shape>/`.

```sh
go tool pprof -top -cum engine/bench/runs/latest/bench.test engine/bench/runs/latest/cpu-links-on-one-key.pprof
go tool pprof -http=: engine/bench/runs/latest/bench.test engine/bench/runs/latest/cpu-links-on-one-key.pprof
```

A profile also samples the untimed setup: the one load per sub-benchmark and the forks. `-focus='kernel\.Handle$'` keeps only the Kernel's own calls. Once each Kernel module is its own package, `-top` by package shows which module takes the time.

For an execution trace, take Go's own flag: `cd engine && go test ./bench -run '^$' -bench 'Reaction/links-on-one-key/N=200' -trace trace.out`.
