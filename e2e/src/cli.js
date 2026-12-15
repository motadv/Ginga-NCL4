import { mkdir, readFile, rm } from 'node:fs/promises';
import { availableParallelism } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from './args.js';
import { launchChrome } from './browser.js';
import { checkCodecs } from './codecs.js';
import { createRun, isAbortError } from './run.js';
import { passed, runSuite } from './suite.js';
import { buildSummary } from './summary.js';
import { defaultRunScenarios, disabledLine, isTvScenario, loadScenarios, selectScenarios, shardScenarios, skipDisabled } from './scenarios.js';
import { checkBundleServed, publishEdit, readCurrentApp, stackConfig, startWorkers, switchApp, upStack } from './stack.js';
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
    const { select, watch, pace, check, saveBaseline: save, trace, all: includeAll, shard, jobs } = parseArgs(args);
    const loaded = await loadScenarios(join(e2e, 'scenarios'));
    let selected;
    let skippedTv = false;
    if (check) {
        selected = selectScenarios(loaded, select);
        return checkSuite(selected);
    }
    if (watch) {
        selected = !select ? defaultWatchScenarios(loaded) : selectScenarios(loaded, select);
    } else if (select) {
        selected = selectScenarios(loaded, select);
    } else if (includeAll) {
        selected = loaded;
    } else {
        selected = defaultRunScenarios(loaded);
        skippedTv = loaded.some(isTvScenario);
    }
    if (watch && !select && !selected.length) {
        console.log('e2e: no tv-* Scenario is enabled yet, so there is nothing to watch; name one with -s');
        return 0;
    }
    if (trace && selected.length !== 1) throw new Error(`--trace records one Scenario, and '${select[0]}' matches ${selected.length}`);
    const { scenarios: enabled, skipped } = skipDisabled(selected, select);
    const scenarios = shard ? shardScenarios(enabled, shard.index, shard.total) : enabled;
    const problems = checkScenarios(scenarios, {});
    if (problems.length) throw new Error(problems.join('\n'));
    if (skippedTv) console.log("e2e: skipping tv-* Scenarios by default (use --all, -s 'tv-*' or 'make e2e-tv' to run them)");
    if (skipped.length) console.log(['WARNING: skipping disabled Scenarios:', ...skipped.map(disabledLine)].join('\n'));
    if (!scenarios.length) {
        console.log('e2e: every selected Scenario is disabled, so none ran; name one with -s to run it anyway');
        return 0;
    }
    if (shard) console.log(`e2e: shard ${shard.index}/${shard.total} (${scenarios.length} Scenario${scenarios.length === 1 ? '' : 's'}).`);
    if (pace) console.log(`e2e: ${pace[0].toUpperCase() + pace.slice(1)} pace, ${PACES[pace] / 1000} s before each input.`);

    const workerCount = resolveJobs({ watch, trace, save, pace, jobs, count: scenarios.length });
    if (workerCount > 1) console.log(`e2e: running ${scenarios.length} Scenarios across ${workerCount} parallel workers.`);

    const config = stackConfig(repo);
    const chrome = await launchChrome({ watch });
    const runsDir = watch ? undefined : join(e2e, 'runs', 'latest');
    const traceFile = runsDir && join(runsDir, TRACE_FILE);
    const metadata = watch ? undefined : revision(repo);
    let runs = [];
    let summary;
    let recording;
    let workers = { configs: [config], close: async () => {} };
    let initialApp;
    let shouldRestoreApp = false;
    let abortedSignal;
    const stopController = new AbortController();
    const stopOnSignal = (name) => {
        abortedSignal = name;
        stopController.abort();
    };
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
                runScenario: (scenario, { watch: watched }) => playScenario(scenario, config, chrome, undefined, { watch: watched, restoreEach: true }),
            });
        }
        for (const sig of ['SIGINT', 'SIGTERM']) process.on(sig, stopOnSignal);
        initialApp = await readCurrentApp(config);
        shouldRestoreApp = true;
        if (initialApp) await switchApp(config, '');
        workers = await startWorkers(repo, config, workerCount);
        await rm(runsDir, { recursive: true, force: true });
        if (trace) {
            await mkdir(runsDir, { recursive: true });
            recording = await recordTrace(config.engineDebugURL, traceFile);
        }
        const suite = await runSuite({
            scenarios,
            concurrency: workerCount,
            signal: stopController.signal,
            runScenario: async (scenario, workerIndex) => {
                const workerConfig = workers.configs[workerIndex];
                const folder = `${scenario.bundle}-${scenario.name}`;
                const run = await playScenario(scenario, workerConfig, chrome, join(runsDir, folder), { pace, restoreEach: false, signal: stopController.signal });
                await writeRun(join(runsDir, folder), run);
                console.log(`${passed(run) ? 'pass' : 'FAIL'} ${scenario.id} ${scenario.name}${run.result.ok ? '' : `: ${run.result.reason}`}`);
                return run;
            },
        });
        runs = suite.runs;
        summary = buildSummary({ runs, skipped, outputDir: runsDir });
        if (abortedSignal) return abortedSignal === 'SIGINT' ? 130 : 143;
        return suite.code;
    } finally {
        for (const sig of ['SIGINT', 'SIGTERM']) process.off(sig, stopOnSignal);
        await workers.close().catch(() => {});
        if (shouldRestoreApp && initialApp !== undefined) {
            await switchApp(config, initialApp).catch((err) => console.error(`e2e: could not restore '${initialApp}': ${err.message}`));
        }
        await chrome.close().catch(() => {});
        if (recording) {
            await recording.stop().then(
                () => console.log(`Trace: ${traceFile} (inspect with 'go tool trace ${traceFile}', see e2e/README.md)`),
                (err) => console.log(`WARNING: the trace was not recorded: ${err.message}`),
            );
        }
        if (metadata && !abortedSignal) {
            const segments = runs.flatMap((run) => measurePaths(run, {
                doc: run.config.docPrefix(run.bundle), svc: run.config.servicePrefix, displayTopic: run.config.displayTopic,
            }));
            const outputs = await writeOutputs(runsDir, runs, segments, metadata);
            const baseline = join(e2e, 'baseline');
            console.log(`\n${await compareBaseline(baseline, outputs, metadata.host)}`);
            if (save && runs.length === scenarios.length) {
                await saveBaseline(baseline, outputs, { keepOthers: Boolean(select) || !includeAll });
                console.log(`Saved Baseline for ${runs.length} Scenario${runs.length === 1 ? '' : 's'}: ${baseline}`);
            } else if (save) {
                console.log(`Baseline not saved: ${scenarios.length - runs.length} of ${scenarios.length} Scenarios did not run.`);
            }
        }
        // Last, so a tail of the output always shows the verdict.
        if (summary) console.log(`\n${summary}`);
    }
}

function resolveJobs({ watch, trace, save, pace, jobs, count }) {
    if (watch || trace || save || pace || count <= 1) return 1;
    if (jobs !== undefined) return Math.min(jobs, count);
    if (process.env.CI) return 1;
    return Math.min(4, Math.max(1, Math.floor(availableParallelism() / 2)), count);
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

async function playScenario(scenario, config, chrome, dir, { watch, pace, restoreEach = true, signal } = {}) {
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
        signal,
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
                const target = restoreEach ? activeApp : '';
                run.observe({ kind: 'restore-request', at: now(), app: target });
                await switchApp(config, target);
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
        scenario: scenario.id, name: scenario.name, bundle, config, tests: scenario.tests, steps: scenario.steps,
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
