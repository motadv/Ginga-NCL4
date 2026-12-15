# e2e harness

End-to-end tests: each **Scenario** drives the real stack (the Engine, the broker and the Player in Chrome) through an NCL app and records what happened.

## Quick start

```bash
scripts/e2e                            # run every enabled non-tv-* Scenario
scripts/e2e --all                      # run every enabled Scenario, including tv-*
scripts/e2e -s 'tv-*'                  # run the tv-* Scenarios (or: make e2e-tv)
scripts/e2e -s focus/03                # run one Scenario
scripts/e2e --pace normal -s tv-shopping  # run headless at Normal's pace
scripts/e2e --check                    # validate Scenarios without the stack or browser
scripts/e2e --all --save-baseline      # run and save a Baseline for the full suite
scripts/e2e --trace focus/03           # run one Scenario and record the Engine's execution trace
```

The terminal summary prints last, after the Baseline comparison, and lists passes, failures and skipped Scenarios. For a failure, open its `timeline.txt` in `e2e/runs/latest/` and find the failing step and the observations around it.

Each run rebuilds and starts the stack, which stays up afterwards. Stop it with `make down`.

Running Scenarios requires Node 24, Docker, Google Chrome (`google-chrome`, with H.264/AAC/MP3 support), and the Noto Sans font. `--check` needs Node and Docker only. Both read the App bundle with `ncl-paths`, which runs in the `dev` container.

In CI, `check` validates the Scenario files through `make check`. The `scenarios` job runs every enabled Scenario and uploads `e2e/runs/latest/` as the `scenario-run` artifact. The separate `paced` workflow replays the `tv-*` bundles at Normal pace when a PR is marked ready for review (or on `workflow_dispatch`), where a window the show's clock must meet is not hidden by Fast.

## Demo: watch it run

```bash
scripts/e2e -w -s focus/06
scripts/e2e -w -s edit/04 focus/03
```

Chrome opens one window holding the Player (1280×720) and the control panel (520 wide, the window's full height) side by side, so no window manager can stack one over the other. Each selected Scenario plays at once. The panel's left column holds a display-only remote, the speed choice and **Again**/**Done**; its right column holds the Scenario's title, a grey line with its id and `tests` citations (the whole sentence on hover), the status, the Watch instructions and the log.

- **Remote.** Each pressed key lights for about 300 ms. Every other input shows on the remote's screen as an icon and one short line: ✋ `hand pose · POINTING_UP`, 🎤 `voice · "repeat"`, 📡 `broadcast edit · addNode → poll`, and once Remote devices exist, 📱 a device's answer. An unknown modality gets ✳️ and keeps its name. The line stays for 1.5 s or until the next input.
- **Pacing.** Normal waits 1.5 s before each input (the default) and Fast 0.3 s. Checks always run unpaced, so an `expect`'s timing stays real. A thin bar under the controls fills over the wait and waits empty while a check runs. There is no slower speed and no pause: a document keeps its own clock, such as a show's time anchors, which would overtake inputs held back any longer. A Scenario is written to Normal's pace, and Fast is always safe since every input waits for the state it needs. `--pace normal` runs the same pace headless, writing `runs/latest/` like any other run.
- **Watch instructions.** Consecutive steps with the same `see:` share one line. The current line is highlighted, a done line goes faint with ✓, and a failed line is tinted red with ✗.
- **Log.** Rows are stamped in seconds from the Scenario's start, to two decimals. It lists every input with its icon, and each check as ✓ or ✗ with its pattern (two lines at most, the whole on hover) and its reason on the next line. A `pixels` check shows – and "not sampled while watching".
- **Again and Done.** Both work at any time. **Again** reads **Restart** while the replay runs and restarts it from the top. **Done** moves on to the next Scenario. When the last one is done the window closes. The speed is kept across both.

Watch mode judges nothing. A failing `expect` or `never` is logged with its reason and the replay goes on, and the command exits 0. It writes nothing: no `runs/`, no Timeline and no captures, which are skipped. It samples no `pixels` either, since a screenshot of the Player visibly disturbs the page being watched. The terminal prints one line per Scenario played. Without `-s`, it plays the enabled Scenarios of the `tv-*` bundles; when there are none it says so and exits.

The harness restores the previously active app when a replay ends or the window closes. The window's page is `src/control.html`; the Player plays unchanged in its frame, with keys, screenshots and probe boxes taken from that frame, and without the title bar an unwatched run draws over the stage.

Every run also plays an inaudible tone, from a page of its own or from the watch window in `-w`, so the host's audio sink never suspends: its wake freezes a video for ~0.7 s. Before each Scenario the harness restarts the tone if it stopped or its window was closed.

## Options

| Flag | Does |
| --- | --- |
| *(none)* | Runs every enabled non-`tv-*` Scenario (using parallel workers locally). |
| `--all` | Includes the `tv-*` Scenarios in an unwatched run (used by PR CI and `make e2e ALL=1`). |
| `-s <sel>…` | Runs only the Scenarios you select. A selector is an id (`focus/03`), a name (`focus/back-and-forth`), a whole bundle (`focus`), or a glob over those (`'tv-*'`, `*/01`; quote it so the shell does not expand it). Give several at once or repeat the flag. A selector that matches nothing stops the run. A bundle or a pattern leaves out its disabled Scenarios; an id or a name runs a disabled one anyway. |
| `-j <n>` | Runs up to `n` Scenarios in parallel across isolated Engine+Launcher workers sharing the broker and Player. Defaults to parallel locally (up to 4) and 1 in CI, `-w`, `--pace`, `--save-baseline` and `--trace`. |
| `--shard <k>/<N>` | Runs deterministic slice `k` of `N` (balanced by estimated duration) for CI matrix jobs. |
| `-w` | Watch mode: visible Chrome with the Player beside a control panel that replays each Scenario, shows every input and each check against its Watch instructions, and judges nothing. With no `-s`, plays the enabled `tv-*` Scenarios. |
| `--pace <pace>` | Runs headless at `normal` (1.5 s before each input) or `fast` (0.3 s), writing `runs/latest/` and judging each check like any other run. Use it for a Scenario whose document runs on its own clock, where Fast can hide a window that Normal's pace shifts. Not with `-w`, `--check`, `--save-baseline` or `--trace`. |
| `--check` | Checks every Scenario's steps and the object paths they name against the bundle's runtime tree, and exits 1 on any problem. |
| `--save-baseline` | Saves the run's results and timings to `e2e/baseline/` after comparing with the previous Baseline. Use with an unwatched run. |
| `--trace <sel>` | Runs the one Scenario the selector names and records the Engine's execution trace for its whole length into `runs/latest/trace.out` ([Execution trace](#execution-trace)). Not with `-s`, `-w`, `--check` or `--save-baseline`. |

`npm test` (inside `e2e/`) tests the harness itself on scripted events, with no stack.

## Scenarios

| Id | Checks (norm) |
| --- | --- |
| `focus/03-back-and-forth` | Focus navigation with the arrow keys (A.3.13) |
| `focus/04-focus-lost` · `05-repeated-focus-index` | Edge cases of Focus (A.3.13) |
| `focus/06-enter-selects` · `08-keyless-link-needs-focus` | Selection (A.3.13 p.141) |
| `focus/07-keys-reach-links` | Keys reaching the media being presented (A.3.18, Table A.29) |
| `anchor/01-begin-starts` · `02-end-stops` | A link on a time anchor's begin and end (A.3.6 pp.117–118, A.3.9 p.129 Table A.23) |
| `anchor/03-next-image-replaces` | Back-to-back anchors swapping one image for the next (A.3.6 pp.117–118, A.3.9 p.129) |
| `anchor/04-repeated-occurrence` | An anchor occurring again when its media restarts (A.3.9 pp.126–127, A.4.2.1 p.179) |
| `anchor/05-start-on-an-anchor` | A start on an anchor, skipping an anchor in progress (A.4.2.1 p.179, ADR main-player-timing) |
| `anchor/06-a-seek-while-paused` | A seek on a paused video leaving it paused, the area it leaves stopping and the area at the target starting on the resume (A.4.2.11 p.184, A.4.2.1 p.180, A.4.2.5 p.182, #654) |
| `link/01-onbegin-chain` · `02-onend-chain` | Links chained by onBegin and by onEnd (A.3.9 p.129 Table A.23) |
| `link/03-link-level-delay` · `04-bind-delay` | An action's delay from a `<linkParam>` and from a `<bindParam>` (A.3.8 p.124, A.3.9 pp.133–134, Conformance A.3.9/links) |
| `link/05-abort-is-no-end` | An abort not firing an onEnd link (A.3.9 p.129 Table A.23) |
| `set/01-set-position` · `02-set-size` | A `set` on position and on size (A.3.9 p.132 Table A.26, A.3.7 p.122 Table A.21) |
| `set/04-set-visible-shows` | A `set` of `visible` hiding a media and showing it again (A.3.9 p.132 Table A.26, A.3.7 p.122 Table A.21) |
| `set/05-set-duration-animates` | A `set` with `duration` changing the value over time (A.3.14 pp.141–142, A.3.9 p.133) |
| `set/06-set-location-moves` · `07-set-size-resizes` · `08-set-bounds-moves-and-resizes` | A `set` on the List properties `location`, `size` and `bounds`, one SET for all their members (A.3.6 p.119) |
| `set/09-authored-bounds-places` | Authored `bounds` determining placement (A.3.6 p.119, A.3.7 p.123) |
| `set/10`–`12` | Reading geometry from a region or descriptor parameter and setting geometry through a port (A.3.6 pp.118–119, A.3.7 p.123) |
| `switch/01-rule-picks-member` | A switch presenting the member whose rule a settings property satisfies (A.3.10 p.135) |
| `switch/02-set-keeps-choice` | A settings change leaving a presented switch's choice (A.3.10 p.136) |
| `switch/03-restart-picks-again` | A switch started again picking the new member, and not restarting the old one (A.3.10 p.136) |
| `import/01-imported-media-presented` | A media reused from an Imported document, presented with that document's src and region (A.3.12 pp.138–139, Conformance A.3.12/import) |
| `import/02-imported-descriptor` · `03-imported-connector` | A host media and a host link naming a descriptor and a connector through the Alias (A.3.12 p.138) |
| `import/04-reused-context-link` | A context reused from an Imported document bringing its link along (A.3.12 p.139, Conformance A.3.12/reuse-copies) |
| `import/05-imported-body-not-presented` | The Imported document's own body not presented (A.3.12 p.138, Conformance A.3.12/import) |
| `reuse/01-one-object-named-by-referent` · `02-referrer-start-begins-referent` | An instSame Referrer presented as its Referent's one object, and its start beginning the Referent's own presentation (A.3.12 p.139, Conformance A.3.12/reuse-instance) |
| `reuse/03-starting-values` | A Reuse group starting from its Referent's values, then those its member adds (A.3.12 p.139, A.3.6 p.118, Conformance A.3.12/reuse-property) |
| `reuse/04-new-referrer-alone` | A new Referrer presented alone, its Referent left unstarted (A.3.12 p.139) |
| `preparation/01-end-on-player-report` | onEndPreparation firing on the Player's report that the content is loaded (A.4.2.10 p.183, ADR per-node-topics) |
| `preparation/02-start-does-not-wait` · `03-stops-before-display` | A bare start sending its START right after its PREPARE, and its preparation stopping before the display begins (A.4.2.1 p.179, A.4.2.10 p.184, ADR per-node-topics) |
| `preparation/04-missing-content-aborts` | Content the Player cannot load aborting its preparation, firing onAbortPreparation and presenting nothing (A.4.2.1 p.179, Table A.23, ADR per-node-topics) |
| `nclua/01-start-runs-script` | An NCLua object's start running its script, which hears its start, and firing onBegin (A.4.5 p.188, ABNT NBR 25608 D.3.2 p.361, Conformance D.3/lua-state) |
| `nclua/02-own-stop-fires-onend` | A script's own stop ending its object naturally and firing onEnd (D.5.5 p.386, ADR nclua) |
| `nclua/07-assessment-asks-the-script` | A link's assessment calling a function of the script (A.4.5 p.188, ADR nclua) |
| `nclua/10-script-reads-settings` | A script reading the `settings` value a link set (D.6 p.416, ADR nclua) |
| `nclua/11-script-error-fires-onabort` | A script's uncaught error aborting its object and firing onAbort (D.3.2 p.362, Conformance D.3/lua-state) |
| `nclua/12-own-area-stop-fires-onend` | A script's stop of its own area firing the area's onEnd (A.4.5 pp.187–188, D.5.5 p.386, ADR nclua) |
| `nclua/13-set-lasts-until-script-ends-it` | A link's set reaching the script and its onEndAttribution firing once the script ends it (A.4.2.6 p.183, A.4.5 p.187, ADR nclua) |
| `nclua/15-set-value-from-script` | A set's `$role` value read from a property only the script computes (A.3.9 p.132, A.4.5 p.188, ADR nclua) |
| `nclua/16-set-before-start-reaches-script` | A set made before the script starts reaching it once it runs (A.4.5 p.188, ADR nclua) |
| `keymaster/02-engine-does-not-navigate` | Cursor keys reaching the script while Focus stays put (A.3.13 p.141, D.5.3 p.385, ADR per-node-topics) |
| `keymaster/04-link-hands-control` | A link setting `application.currentKeyMaster` to hand control to the script (A.3.13 p.141, Table A.19, ADR per-node-topics) |
| `keymaster/05-back-returns-focus` | BACK returning key control to the Engine and Focus to the media `application.currentFocus` names (A.3.13 p.141, A.3.5 p.114, ADR per-node-topics) |
| `keymaster/06-back-with-engine-control-selects` | BACK to a script only returning control, and BACK with the Engine holding it firing the links keyed on it (A.3.13 p.141, A.3.18 Table A.29) |
| `canvas/01`–`04` | Drawing primitives, absence of a canvas without a region, text measurement and image composition (D.4.2–D.4.6) |
| `canvas/06-timer-slides-a-bar` | A script drawing again on each `event.timer` callback, so a bar slides (D.5.2 p.383, D.4.6 p.379) |
| `edit/01`–`04`, `07`, `10`–`12` | Property edits, scheduling, ignored commands, playback control, and removal of links and nodes (A.3.22.2, Table A.38) |
| `edit/13-script-added-media-starts` · `14-script-removal-aborts-media` | A script adding a media and a link from its area by Lua `edit`, starting the media through the area, then removing it while it occurs (D.5.6 p.386, Table A.38 p.174, ADR editing) |
| `edit/15-restart-keeps-document-edit` | A restart keeping a broker's document-scoped edit and dropping a script's presentation-scoped one (Table A.38 p.171, D.5.6 p.386, ADR editing) |
| `edit/16-service-adds-a-context-and-a-link` | A service adding a context whose media are placed by properties, a timed link starting it on an attribution, and its own key link starting the second media (A.3.6 p.119, A.3.9 Table A.23, A.3.18 Table A.29, A.3.22.2 Table A.38, D.5.6 p.387) |
| `tv-poll/01-broadcaster-adds-a-live-poll` | The [live-broadcast poll](../docs/architecture/06-runtime.md#live-broadcast-poll-an-edit-from-the-transport) as one demo: a broadcaster adds a poll the App never had, with the starting link timed and the closing one bound to the question; the viewer answers YES on the TV; a broken update is refused whole; the transport pauses and resumes the show; the card leaves with the question (A.3.6 p.119, A.3.9 Table A.23, A.3.18 Table A.29, A.3.22.2 Table A.38, A.4.1 p.178, D.5.6 pp.386-387) |
| `tv-shopping/12-viewer-shops-the-live-show` | The [NCLua-driven app](../docs/architecture/06-runtime.md#nclua-driven-app-a-script-holds-the-keys) as one demo: a viewer lets the SNEAKERS offer expire, opens the shop on LAMP, gets the empty-basket hint from GREEN, picks FOOTWEAR, buys SNEAKERS and LAMP, sees the carousel follow the show to SOFA, checks out with the total the script computes and closes the shop as the SOFA offer expires (A.3.6, A.3.9, A.3.13, A.4.2.6, A.4.5, D.4–D.5). |
| `tv-shopping/13-show-shrinks-over-a-second` | The show shrinking into the corner as the shop opens and growing back as it closes, over the sets' 1 s `duration` (A.3.14 pp.141–142, A.3.9 p.133, A.3.6 p.119) |

A failed step or an unexpected Player console error fails the Scenario. A console error whose source contains one of the Scenario's `expectedErrors`, such as the browser's 404 for a media the Scenario leaves missing on purpose, fails nothing. The harness alone decides each Scenario; `-w` replays it without judging and writes no result.

## Layout

- `scenarios/<bundle>/NN-name.json`: one Scenario per file, id `<bundle>/NN`.
- `bundles/<bundle>/`: the NCL apps, served under `/apps` in the stack.
- `bundles/media/`: the shared test media (see [Test media](#test-media)).
- `runs/latest/`: the latest unwatched run (gitignored).

To write a new Scenario or bundle, see `.claude/skills/e2e/AUTHORING.md`.

## Run outputs

Each unwatched run replaces `e2e/runs/latest/`. Copy that directory to keep a run. The files in each Scenario folder use the Scenario's bundle and filename, such as `focus-03-back-and-forth/`.

| File | Contents |
| --- | --- |
| `results.jsonl` | One row per Scenario with its id, host, commit, dirty flag, result, failing step and reason if any, and duration in milliseconds. |
| `segments.jsonl` | Each measured Segment for an input, with the Scenario, Path, input, step, Segment, start and end stamps, duration in milliseconds, and Reaction message count. Each `total` row also carries the Reaction's work counts. Step numbers start at 1. The opening has no step. |
| `timings.jsonl` | Count, mean, min, median, p95 and max in milliseconds, grouped by Scenario, Path and Segment. The `total` rows also sum the work counts per Scenario and Path. |
| `<scenario>/timeline.json`, `timeline.txt` | Broker messages, Metrics, Player receives, inputs, stage changes and assertions in stamp order. The text shows milliseconds from Scenario start. |
| `<scenario>/capture-N.png` | Screenshots from capture steps. |
| `<scenario>/console.txt`, `probe-N.json` | Player console lines and snapshots of the stage at checks. |
| `trace.out` | With `--trace`, the Engine's Go execution trace for the run. |

The fixed Paths are `open`, `key`, `recognize` and `edit`. Each uses stamps from the participants that handle the input, at the Engine's whole-millisecond resolution. A Segment is omitted if either stamp is missing or the stamps cannot establish a nonnegative duration. For example, today's load Metric combines fetching and parsing, so the two individual Segments are omitted. The Timeline keeps the source precision and the broker tap's arrival stamps. See the [Path and Segment definitions](../docs/architecture/measurement.md#scenario-runs-paths-and-segments).

## Execution trace

`scripts/e2e --trace <sel>` asks the Engine's `/debug/pprof/trace` endpoint (published on `ENGINE_DEBUG_PORT`, `7859` by default) for a trace when the stack is up, and ends it when the Scenario ends. The Engine serves the endpoint only with `NCL_METRICS=1`, which the stack sets; an Engine built before the endpoint existed needs `docker compose up -d --build engine`.

Open the trace with `go tool trace e2e/runs/latest/trace.out`. Each Reaction is a `reaction` task, and each module call inside it a region named for the module (`engine`, `output`):

- **User-defined tasks** lists the `reaction` tasks by duration. Pick a slow one to see its regions and goroutine events on one timeline.
- **User-defined regions** gives each module's time summed across Reactions.

Match a task to its Metric in `timeline.txt` by time: a task's span sits inside its Metric's `startedAt`→`steppedAt`. Tracing adds overhead, so the run's timings are reported but not comparable with the Baseline. See [Kernel time per module](../docs/architecture/measurement.md#kernel-time-per-module).

## Baseline

A run compares its results, timings and work counts against `e2e/baseline/results.jsonl` and `timings.jsonl` when they exist. The timing comparison warns on a different host. Work counts are compared exactly, including across hosts. The Scenario outcomes determine the exit status.

Run `scripts/e2e --save-baseline` to replace the Baseline with the completed run's results and timings, tagged with the host and commit; disabled Scenarios leave it. With `-s`, only the selected Scenarios' rows are replaced; the rest of the Baseline stays. If any selected Scenario did not run, nothing is saved. Commit Baseline files separately when you want to keep them in the repository.

## Steps

A Scenario has a `bundle`, a one-line `title`, a `tests` line naming the behaviour and its norm citation, and a list of `steps`. Every step has a one-line `see` Watch instruction.

| Step | Value |
| --- | --- |
| `key` | A Player key name, such as `CURSOR_RIGHT`, `ENTER`, `BACK`, `RED` or `0`. The harness presses it in the browser. |
| `recognize` | An object with `modality` and `key`. The harness sends the key on the service's Recognition topic for that modality. The current Engine handles `handPose` (A.3.18 pp.148–149). |
| `edit` | An editing command object with a non-empty `id` and `command`, sent to the Launcher (A.3.22.1–2 p.167). |
| `expect` | A pattern that must match during the check window. |
| `never` | A pattern that must stay unmatched throughout the window. |
| `pixels` | A map of `"x,y"` points to `"#rrggbb"` colours. Points are CSS pixels relative to the stage's top left. The probe samples composited pixels with the Scenario title hidden. |
| `capture` | `true`, to save a screenshot as evidence. |

**Windows.** Give a check `within: [lo, hi]` in milliseconds. Both limits are included. Defaults are `[0, 5000]` for state checks and `[0, 2000]` for stage and pixel checks. The reference is the previous step's moment. An input uses its send stamp, a successful match uses its observation stamp, a clean `never` uses the end of its window, and a capture uses its completion stamp. A default visual window starts when its check begins, allowing the Player to converge after state delivery. Explicit `within` windows keep the previous step’s stamp as their reference. Opening checks start once the bundle has settled; state already true then can match.

**State patterns.** `{"e2eFocus/blue/presentationEvent/state": "occurring", "e2eFocus/red/focus": null}` checks the document's projection by wire path below `{doc}`, including the body level. Values use subset matching and comparators; `null` requires absence. `{"editResults": {"e1": {"outcome": "ignored"}}}` checks an edit's result. `--check` validates paths through `ncl-paths`. An `expect` on `nodes` makes the checked node ids known to later state and stage patterns, including nodes a script adds. The adapter applies retained state immediately on subscribe, clears it on an app switch, and applies each live Reaction only after its Metric's message count agrees. State windows use the Metric's `now`. A state check after an input waits for that input's Reaction, the first Metric whose `ref` names the input (a key, a Recognition's key, or the edit topic) stamped at or after the input, and decides on it at once; it opens on the state that Reaction left, and fails when no such Reaction arrives within its window. Any other state check considers the state already true at the start of its window. What a check cannot decide from a Reaction, such as a `never` window or a due timer, it decides once a 500 ms delivery horizon has passed; a Reaction arriving older than that horizon fails the run as a late Reaction, and an incomplete Reaction fails it too. See [the state decision](https://github.com/motadv/NCL4/issues/450).

**Stage patterns.** `{"stage": {"blue": {"highlight": {"color": "white"}}, "red": null}}` checks stage contents by composition path. `{}` requires presence, `null` requires absence, and `"*"` applies the same pattern to every path the check leaves unnamed. Stage records include `tag`, `src`, `geometry`, `box`, `zIndex`, `visible`, `opacity`, `highlight`, and where applicable `text`, `font` (a `text/plain` media's computed `family`, `size`, `style`, `variant`, `weight` and `color`) and `play`. A `text/html` page runs sandboxed from the probe, so its styling is checked with `pixels`. The harness reads stage changes and samples the stage during the check. Pixel checks sample the rendered stage during their window.

State and stage field patterns support `{">=": n}`, `{"<=": n}` and `{"between": [lo, hi]}`.

**Scenario options.** `expectedErrors` lists permitted Player console error sources by substring. `disabled` gives the reason a Scenario is skipped and names its tracking issue. Selecting a disabled Scenario by id runs it explicitly. `--check` validates disabled Scenarios too.

See the [authoring guide](../.claude/skills/e2e/AUTHORING.md) for examples and [the norm index](../docs/norm/INDEX.md) for citations.

## Test media

`bundles/media/` is generated by `./generate-media` (needs ffmpeg and fontconfig), produces the same bytes on every run on the same machine, and is committed. Every image and video shows its label on a solid colour, at 640×360 unless it is drawn at its region's size, so a screenshot tells you which one is on the stage. Videos also burn in their play time at the bottom.

| Files | Content |
| --- | --- |
| `video-a.mp4`, `video-b.mp4` | `VIDEO A` on blue and `VIDEO B` on orange, 10 s, H.264 and AAC at 25 fps |
| `video-c.mp4` | `VIDEO C` on green, 3 s |
| `image-1.png` … `image-6.png` | `IMAGE 1` … `IMAGE 6` on red, blue, green, purple, orange and teal |
| `tone-low.mp3`, `tone-mid.mp3`, `tone-high.mp3` | Tones of 220, 440 and 880 Hz, 2 s |
| `shop-show.mp4` | The shopping show, 60 s: the `HTV` logo and `LIVE · HOME & STYLE` across the top, the play time at the bottom, and `NOW SNEAKERS` (2–8 s), `NOW LAMP` (10–38 s) and `NOW SOFA` (40–54 s) each on its product's colour |
| `product-sneakers.png`, `product-lamp.png`, `product-sofa.png` | The products' photo cards: `SNEAKERS` on coral, `LAMP` on amber and `SOFA` on sea green |
| `shop-offer.png`, `shop-header.png`, `shop-footwear.png`, `shop-lighting.png`, `shop-furniture.png`, `shop-legend.png`, `shop-added.png`, `shop-empty.png` | The shop's offer, panel, categories, key legend and messages, each at its region's size: `PRESS RED TO SHOP`, `HTV SHOP`, `FOOTWEAR`, `LIGHTING`, `FURNITURE`, `GREEN  CHECKOUT`, `ADDED TO BASKET` and `YOUR BASKET IS EMPTY` |
| `talk-show.mp4` | The talk show, 32 s: the `HTV` logo and `TALK · LIVE THIS AFTERNOON` across the top, the play time at the bottom, and `THE HOST ASKS · MORE TREES?` on a purple banner (10–24 s) |
| `poll-question.png`, `poll-yes.png`, `poll-no.png` | The live poll's purple card (`LIVE POLL`, `SHOULD THE CITY PLANT MORE TREES?`, `1: YES 2: NO`) and its green and blue-grey replies (`THANKS FOR VOTING — YES`, `THANKS FOR VOTING — NO`), each at the size its properties place it |
| `serif-bold.ttf` | fontconfig's bold serif font, for a `<fontBase>`: a face no Player ships |

A bundle uses the media through a relative symlink: `ln -s ../media shared`, then `src="shared/video-a.mp4"`.

### Scenario title

The harness puts the Scenario id and title at the top of the Player page, outside `#stage`. Watch mode and captures include it while stage probes count only the bundle's media.

The harness waits for the Player's MQTT readiness marker, then asks the Launcher to switch bundles. Step 1 runs once the document has started and its opening media have drawn. The Timeline records the Launcher publish, the Player receives, and the Player's keydown and key publish stamps. The harness restores the previous app through the Launcher after each Scenario.
