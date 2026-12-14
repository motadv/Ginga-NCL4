import { mkdir, readFile, rm } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from './args.js';
import { launchChrome } from './browser.js';
import { checkCodecs } from './codecs.js';
import { createRun, isAbortError } from './run.js';
import { passed, runSuite } from './suite.js';
import { buildSummary } from './summary.js';
import { disabledLine, loadScenarios, selectScenarios, skipDisabled } from './scenarios.js';
import { checkBundleServed, publishEdit, stackConfig, switchApp, upStack } from './stack.js';
import { now, openTap } from './tap.js';
import { compareBaseline, revision, saveBaseline, writeOutputs } from './outputs.js';
import { measurePaths } from './segments.js';
import { checkScenarios } from './check.js';
import { inspectBundles } from './bundle-info.js';
import { writeRun } from './timeline.js';
import { recordTrace } from './trace.js';
import { defaultWatchScenarios, runWatch } from './watch.js';
import { PACES } from './pace.js';

const TRACE_FILE = 'trace.out';

const e2e = join(dirname(fileURLToPath(import.meta.url)), '..');
const repo = join(e2e, '..');

async function main(args) {
    const { select, watch, pace, check, saveBaseline: save, trace } = parseArgs(args);
    const all = await loadScenarios(join(e2e, 'scenarios'));
    const selected = watch && !select ? defaultWatchScenarios(all) : selectScenarios(all, select);
    if (watch && !select && !selected.length) {
        console.log('e2e: no tv-* Scenario is enabled yet, so there is nothing to watch; name one with -s');
        return 0;
    }
    if (check) return checkSuite(selected);
    if (trace && selected.length !== 1) throw new Error(`--trace records one Scenario, and '${select[0]}' matches ${selected.length}`);
    const { scenarios, skipped } = skipDisabled(selected, select);
    const problems = checkScenarios(scenarios, {});
    if (problems.length) throw new Error(problems.join('\n'));
    if (skipped.length) console.log(['WARNING: skipping disabled Scenarios:', ...skipped.map(disabledLine)].join('\n'));
    if (!scenarios.length) {
        console.log('e2e: every selected Scenario is disabled, so none ran; name one with -s to run it anyway');
        return 0;
    }
    if (pace) console.log(`e2e: ${pace[0].toUpperCase() + pace.slice(1)} pace, ${PACES[pace] / 1000} s before each input.`);
    const config = stackConfig(repo);
    const chrome = await launchChrome({ watch });
    const runsDir = watch ? undefined : join(e2e, 'runs', 'latest');
    const traceFile = runsDir && join(runsDir, TRACE_FILE);
    const metadata = watch ? undefined : revision(repo);
    const runs = [];
    let summary;
    let recording;
    try {
        await preflight(chrome, scenarios);
        await upStack(repo);
        if (watch) {
            const control = await chrome.openControl();
            closeOnSignal(control);
            await chrome.ensureTone();
            return await runWatch({
                scenarios,
                control,
                clock: realClock,
                runScenario: (scenario, { watch: watched }) => playScenario(scenario, config, chrome, undefined, { watch: watched }),
            });
        }
        await rm(runsDir, { recursive: true, force: true });
        if (trace) {
            await mkdir(runsDir, { recursive: true });
            recording = await recordTrace(config.engineDebugURL, traceFile);
        }
        const suite = await runSuite({
            scenarios,
            runScenario: async (scenario) => {
                const folder = `${scenario.bundle}-${scenario.name}`;
                const run = await playScenario(scenario, config, chrome, join(runsDir, folder), { pace });
                await writeRun(join(runsDir, folder), run);
                runs.push(run);
                console.log(`${passed(run) ? 'pass' : 'FAIL'} ${scenario.id} ${scenario.name}${run.result.ok ? '' : `: ${run.result.reason}`}`);
                return run;
            },
        });
        summary = buildSummary({ runs, skipped, outputDir: runsDir });
        return suite.code;
    } finally {
        await chrome.close().catch(() => {});
        if (recording) {
            await recording.stop().then(
                () => console.log(`Trace: ${traceFile} (inspect with 'go tool trace ${traceFile}', see e2e/README.md)`),
                (err) => console.log(`WARNING: the trace was not recorded: ${err.message}`),
            );
        }
        if (metadata) {
            const segments = runs.flatMap((run) => measurePaths(run, {
                doc: config.docPrefix(run.bundle), svc: config.servicePrefix, displayTopic: config.displayTopic,
            }));
            const outputs = await writeOutputs(runsDir, runs, segments, metadata);
            const baseline = join(e2e, 'baseline');
            console.log(`\n${await compareBaseline(baseline, outputs, metadata.host)}`);
            if (save && runs.length === scenarios.length) {
                await saveBaseline(baseline, outputs, { keepOthers: Boolean(select) });
                console.log(`Saved Baseline for ${runs.length} Scenario${runs.length === 1 ? '' : 's'}: ${baseline}`);
            } else if (save) {
                console.log(`Baseline not saved: ${scenarios.length - runs.length} of ${scenarios.length} Scenarios did not run.`);
            }
        }
        // Last, so a tail of the output always shows the verdict.
        if (summary) console.log(`\n${summary}`);
    }
}

async function checkSuite(scenarios) {
    const bundles = bundlesOf(scenarios);
    const { paths, wirePaths, wireInterfaces, errors: problems } = await inspectBundles(repo, join(e2e, 'bundles'), bundles);
    for (const bundle of bundles) {
        try {
            for (const path of await openingCanvases(bundle)) {
                if (paths[bundle] && !paths[bundle].includes(path)) problems.push(`bundle ${bundle}: opening canvas '${path}' is not in the bundle`);
            }
        } catch (err) {
            problems.push(`bundle ${bundle}: ${err.message}`);
        }
    }
    problems.push(...checkScenarios(scenarios, paths, wirePaths, wireInterfaces));
    problems.forEach((problem) => console.log(`FAIL ${problem}`));
    console.log(`e2e: checked ${scenarios.length} Scenario${scenarios.length === 1 ? '' : 's'} in ${bundles.length} bundle${bundles.length === 1 ? '' : 's'}, ${problems.length ? `${problems.length} problem${problems.length === 1 ? '' : 's'}` : 'all clean'}`);
    return problems.length ? 1 : 0;
}

const RESIDENT_FONT = 'Noto Sans';

async function preflight(chrome, scenarios) {
    const bundles = bundlesOf(scenarios);
    const { mediaTypes, errors } = await inspectBundles(repo, join(e2e, 'bundles'), bundles);
    if (errors.length) throw new Error(errors.join('\n'));
    const page = await chrome.codecPage();
    try {
        await checkCodecs(mediaTypes, page.canPlay);
        if (!(await page.hasFont(RESIDENT_FONT))) throw new Error(`Chrome has no ${RESIDENT_FONT}, the device's resident font the Player relies on (install the Noto Sans fonts package)`);
    } finally {
        await page.close();
    }
}

async function playScenario(scenario, config, chrome, dir, { watch, pace } = {}) {
    const { bundle } = scenario;
    const startedAt = now();
    let tap;
    let player;
    const sink = {
        recognize: (topic, payload) => tap.publish(topic, payload),
        edit: (command) => publishEdit(config, config.docPrefix(bundle), command),
        press: (key) => player.press(key),
        probe: () => player.probe(),
        pixels: (points) => player.pixels(points),
        capture: (file) => player.capture(join(dir, file)),
    };
    const run = createRun({
        clock: realClock,
        sink,
        expectedErrors: scenario.expectedErrors,
        vars: { svc: config.servicePrefix, doc: config.docPrefix(bundle) },
        ...(watch && watch.runOptions()),
        ...(pace && { pace: PACES[pace] }),
    });
    if (watch) watch.setStart(startedAt);

    let activeApp;
    let result;
    let switched = false;
    try {
        await checkBundleServed(config, bundle);
        if (await chrome.ensureTone()) console.log(`e2e: the keep-awake tone had stopped; restarted it before ${scenario.id}`);
        if (dir) await mkdir(dir, { recursive: true });
        const canvases = await openingCanvases(bundle);
        tap = await openTap(config.brokerURL, run.record);
        await tap.subscribe([config.currentAppTopic, config.appPathTopic(bundle), `${config.docPrefix(bundle)}/#`, config.metricsTopic, config.displayPattern, `${config.servicePrefix}/multimodal/#`]);
        await tap.sync();
        activeApp = lastPayload(run.timeline, config.currentAppTopic) ?? '';
        player = await chrome.openPlayer(config.playerPageURL(bundle), {
            app: bundle,
            title: `${scenario.id}: ${scenario.title}`,
            onStage: (change) => run.observe({ kind: 'stage', ...change }),
            onPlayer: run.observe,
            onConsole: (message) => run.observe({ kind: 'console', at: now(), ...message }),
        });
        const requestedAt = now();
        run.observe({ kind: 'launch-request', at: requestedAt, app: bundle });
        switched = true;
        const { publishedAt } = await switchApp(config, bundle);
        run.observe({ kind: 'launch-publish', at: publishedAt, app: bundle });
        await tap.sync();
        const from = run.timeline.findLastIndex((entry) => entry.kind === 'broker' && entry.topic === config.currentAppTopic && !entry.retained && entry.payload === bundle);
        if (from < 0) throw new Error(`the Launcher did not switch to ${bundle} on the broker`);
        result = await run.settle({ from, bundle, player: player.id, openingCanvases: canvases });
        if (result.ok) result = await run.execute(scenario.steps);
        if (!watch) {
            await tap.sync().catch(() => {});
            await player.probe().catch(() => {});
        }
        if (result.ok && run.failure) result = { ok: false, reason: run.failure };
    } catch (err) {
        if (!isAbortError(err) && !watch?.signal.aborted && result?.ok !== false) result = { ok: false, reason: err.message };
    }

    try {
        if (result?.ok && run.failure) result = { ok: false, reason: run.failure };
    } finally {
        await player?.close().catch(() => {});
        try {
            if (switched) {
                run.observe({ kind: 'restore-request', at: now(), app: activeApp });
                await switchApp(config, activeApp);
                await tap.sync();
            }
        } catch (err) {
            const scenarioFailure = result?.ok ? '' : `${result?.reason ?? 'the replay was stopped'}; `;
            result = { ok: false, reason: `${scenarioFailure}could not restore the previous app: ${err.message}` };
        } finally {
            await tap?.close();
        }
    }
    return {
        scenario: scenario.id, name: scenario.name, bundle, tests: scenario.tests, steps: scenario.steps,
        startedAt, endedAt: now(), foundApp: activeApp, result: result ?? { ok: true },
        timeline: run.timeline, probes: run.probes,
    };
}

async function openingCanvases(bundle) {
    let contents;
    try {
        contents = await readFile(join(e2e, 'bundles', bundle, 'opening.json'), 'utf8');
    } catch (err) {
        if (err.code === 'ENOENT') return [];
        throw err;
    }
    const paths = JSON.parse(contents);
    if (!Array.isArray(paths) || !paths.every((path) => typeof path === 'string' && path) || new Set(paths).size !== paths.length) {
        throw new Error('opening.json must list distinct opening canvas paths');
    }
    return paths;
}

function closeOnSignal(control) {
    const names = ['SIGINT', 'SIGTERM'];
    const onSignal = (name) => {
        names.forEach((other) => process.off(other, onSignal));
        console.log(`e2e: ${name}, closing the control window`);
        control.close();
    };
    names.forEach((name) => process.on(name, onSignal));
}

const bundlesOf = (scenarios) => [...new Set(scenarios.map((s) => s.bundle))];

const realClock = { now, setTimeout: (fn, ms) => setTimeout(fn, ms), clearTimeout: (t) => clearTimeout(t) };

function lastPayload(timeline, topic) {
    return timeline.findLast((entry) => entry.kind === 'broker' && entry.topic === topic)?.payload;
}

main(process.argv.slice(2)).then(
    (code) => process.exit(code),
    (err) => {
        console.error(`e2e: ${err.message}`);
        process.exit(2);
    },
);
