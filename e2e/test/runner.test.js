import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { mkdtemp, readdir, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { createRun, DELIVERY_HORIZON_MS } from '../src/run.js';
import { editMessage } from '../src/state.js';
import { fakeClock } from './fake-clock.js';

const svc = 'aop/svc';
const doc = svc + '/focus/doc';
const focus = doc + '/body/red/focus';
const seen = (steps) => steps.map((step) => ({ see: 'The stage changes.', ...step }));
const flush = () => new Promise((resolve) => setImmediate(resolve));
const wire = (name) => JSON.parse(readFileSync(new URL(`../../engine/wire/testdata/${name}.json`, import.meta.url), 'utf8'));

function fixture(options) {
    const clock = fakeClock();
    const calls = [];
    const sink = {
        press: (key) => calls.push(['press', key]),
        recognize: (topic, payload) => calls.push(['recognize', topic, JSON.parse(payload)]),
        edit: async (command) => { calls.push(['edit', command]); return clock.now(); },
        capture: (file) => calls.push(['capture', file]),
        ...options?.sink,
        probe: async () => ({ at: clock.now(), media: await (options?.sink?.probe?.() ?? []) }),
    };
    const run = createRun({ clock, vars: { svc, doc }, ...options, sink });
    const record = (topic, payload, at = clock.now()) => run.record({ at, topic, payload: JSON.stringify(payload), retained: topic !== svc + '/metrics' });
    return { run, clock, calls, record };
}

test('state expects advance by their matching stamps when stamps tie', async () => {
    const { run, clock, record } = fixture();
    const executing = run.execute(seen([
        { expect: { 'body/red/focus': 'focused' } },
        { expect: { 'body/red/focus': 'selected' }, within: [0, 10] },
    ]));
    clock.advance(20);
    record(focus, 'selected', clock.now() - 10);
    record(focus, 'focused');
    record(focus, 'selected');
    assert.deepEqual(await executing, { ok: true });
    assert.deepEqual(run.timeline.filter((entry) => entry.kind === 'assertion').map((entry) => entry.entry), [3, 5]);
});

test('a late clean never keeps its boundary for state checks and lets the next visual check converge', async () => {
    const { run, clock, record } = fixture({ sink: { probe: () => [{ path: 'red' }] } });
    const executing = run.execute(seen([
        { never: { 'body/red/focus': 'focused' }, within: [5, 20] },
        { expect: { 'body/red/focus': 'selected' }, within: [3, 5] },
        { expect: { stage: { red: {} } } },
    ]));
    clock.advance(4);
    record(focus, 'selected');
    clock.advance(16 + DELIVERY_HORIZON_MS);
    record(focus, 'selected');
    await flush();
    clock.advance(3);
    record(focus, 'selected');
    assert.deepEqual(await executing, { ok: true });
});

test('never catches matching state at its upper bound and prevents subsequent actions', async () => {
    const { run, clock, calls, record } = fixture();
    const executing = run.execute(seen([
        { never: { 'body/red/focus': 'focused' }, within: [2, 20] },
        { capture: true },
    ]));
    clock.advance(20);
    record(focus, 'focused');
    assert.match((await executing).reason, /step 1 \(never\): an excluded state pattern matched/);
    assert.deepEqual(calls, []);
});

test('key, recognition and edit reach their adapters, then a check can match a reply stamped during the HTTP request', async () => {
    const edit = { id: 'e1', command: 'stopDocument' };
    const { run, clock, calls, record } = fixture({
        sink: {
            edit: async (command) => {
                calls.push(['edit', command]);
                const at = clock.now();
                clock.advance(5);
                run.record({ topic: doc + '/edit/result', payload: JSON.stringify({ id: 'e1', outcome: 'applied' }), at: clock.now(), retained: false });
                record(svc + '/metrics', { ...wire('reaction-metric'), app: 'focus', ref: editMessage(doc, command).topic, now: clock.now(), messages: 1 });
                clock.advance(10);
                return at;
            },
        },
    });
    assert.deepEqual(await run.execute(seen([
        { key: 'CURSOR_RIGHT' },
        { recognize: { modality: 'handPose', key: 'OPEN_PALM' } },
        { edit },
        { expect: { editResults: { e1: { id: 'e1' } } }, within: [3, 6] },
        { capture: true },
    ])), { ok: true });
    assert.deepEqual(calls, [
        ['press', 'CURSOR_RIGHT'],
        ['recognize', svc + '/multimodal/handPoseRecognitionEvent/eventNotification', { transition: 'starts', key: 'OPEN_PALM' }],
        ['edit', edit],
        ['capture', 'capture-1.png'],
    ]);
});

test('a stage check uses a matching snapshot and the existing matcher', async () => {
    const { run, clock } = fixture();
    const executing = run.execute(seen([{ expect: { stage: { blue: { zIndex: { '>=': 1 } }, red: null, '*': { visible: true } } } }]));
    await flush();
    clock.advance(10);
    run.observe({ kind: 'stage', at: clock.now(), change: 'draw', path: 'blue', media: [{ path: 'blue', zIndex: 1 }] });
    assert.deepEqual(await executing, { ok: true });
    assert.equal(run.probes[0].media[0].path, 'blue');
});

test('a pixel check samples the composited stage until the expected RGB matches', async () => {
    let samples = 0;
    const { run, clock } = fixture({
        sink: {
            pixels: ([point]) => ({ at: clock.now(), pixels: { [point]: ++samples === 1 ? '#000000' : '#ff0080' } }),
        },
    });
    const executing = run.execute(seen([{ pixels: { '20,50': '#FF0080' } }]));
    await flush();
    clock.advance(50);
    assert.deepEqual(await executing, { ok: true });
    assert.equal(samples, 2);
});

test('a stage failure describes the last mismatch', async () => {
    const { run, clock } = fixture({ sink: { probe: () => [{ path: 'blue', visible: false }] } });
    const executing = run.execute(seen([{ expect: { stage: { blue: { visible: true } } }, within: [0, 40] }]));
    await flush();
    clock.advance(40);
    assert.match((await executing).reason, /blue's visible is false/);
});

test('unexpected Player errors fail a check immediately and expected errors stay in the Timeline', async () => {
    const { run, clock, record } = fixture({ expectedErrors: ['missing.png'] });
    const executing = run.execute(seen([{ expect: { 'body/red/focus': 'focused' } }, { expect: { editResults: { e1: { outcome: 'applied' } } } }]));
    run.observe({ kind: 'console', level: 'error', text: '404', location: 'missing.png', at: clock.now() });
    record(focus, 'focused');
    await flush();
    run.observe({ kind: 'console', level: 'error', text: 'command crashed', at: clock.now() });
    assert.match((await executing).reason, /step 2 \(expect\): the Player's console logged an error: command crashed/);
    assert.equal(run.timeline.filter((entry) => entry.kind === 'console').length, 2);
});

test('a failed adapter call stops the Scenario at its input', async () => {
    const { run } = fixture({ sink: { press: () => { throw new Error('disconnected'); } } });
    assert.deepEqual(await run.execute(seen([{ key: 'ENTER' }])), { ok: false, step: 0, reason: 'step 1 (key): disconnected' });
});

test('a stage check waits for the browser to deliver earlier observations before advancing', async () => {
    const blue = [{ path: 'blue' }];
    let reads = 0;
    const { run, clock, record } = fixture({
        sink: {
            probe: () => {
                if (++reads === 2) run.observe({ kind: 'stage', at: clock.now() - 6, change: 'attach', path: 'blue', media: blue });
                return [];
            },
        },
    });
    const executing = run.execute(seen([
        { expect: { stage: { blue: {} } } },
        { expect: { 'body/red/focus': 'focused' }, within: [0, 10] },
    ]));
    await flush();
    clock.advance(26);
    run.observe({ kind: 'stage', at: clock.now(), change: 'draw', path: 'blue', media: blue });
    record(focus, 'focused', clock.now() - 1);
    assert.deepEqual(await executing, { ok: true });
    assert.equal(run.probes[0].at, clock.now() - 6);
});

function projectionFixture(options) {
    const example = wire('reaction');
    const doc = wire('launch-topics').doc;
    const svc = `aop/${example.service}`;
    const f = fixture({ ...options, vars: { doc, svc } });
    return {
        ...f,
        publication(index, value = example.published[index].payload, retained = false) {
            f.run.record({ topic: example.published[index].topic, payload: JSON.stringify(value), at: f.clock.now(), retained });
        },
        metric(messages, now = f.clock.now(), ref = 'timer') {
            f.record(`${svc}/metrics`, { ...wire('reaction-metric'), app: example.app, now, messages, ref });
        },
        doc,
        topic: (index) => example.published[index].topic,
    };
}

test('never sees only whole Reactions and expect uses Kernel now despite late arrival', async () => {
    const { run, clock, publication, metric } = projectionFixture();
    const media = 'show/menu/video1/presentationEvent/state';
    const anchor = 'show/menu/video1/chorus/presentationEvent/state';
    publication(10, 'occurring', true);
    publication(11, 'sleeping', true);
    const start = clock.now();
    const executing = run.execute(seen([
        { never: { [media]: 'sleeping', [anchor]: 'sleeping' }, within: [0, 20] },
        { expect: { [media]: 'sleeping', [anchor]: 'occurring' }, within: [0, 10] },
    ]));
    clock.advance(10);
    publication(10, 'sleeping');
    await flush();
    publication(11, 'occurring');
    clock.advance(15);
    metric(2, start + 10);
    await flush();
    clock.advance(10);
    metric(0, start + 25);
    assert.deepEqual(await executing, { ok: true });
    assert.equal(run.timeline.filter((entry) => entry.kind === 'state').at(-1).at, start + 25);
});

test('a state check accepts a late Metric by its Kernel stamp and uses null for absent state', async () => {
    const { run, clock, publication, metric } = projectionFixture();
    const start = clock.now();
    const executing = run.execute(seen([{ expect: { 'show/menu/video1/focus': 'focused', 'show/menu/old/focus': null }, within: [2, 10] }]));
    clock.advance(30);
    publication(14, 'focused');
    metric(1, start + 5);
    assert.deepEqual(await executing, { ok: true });
    assert.equal(run.timeline.findLast((entry) => entry.kind === 'assertion').at, start + 5);
});

test('never cannot pass with an incomplete Reaction once the horizon passes its window', async () => {
    const { run, clock, publication } = projectionFixture();
    const executing = run.execute(seen([{ never: { 'show/menu/video1/focus': 'focused' }, within: [0, 10] }]));
    publication(14, 'focused');
    clock.advance(10 + DELIVERY_HORIZON_MS);
    assert.match((await executing).reason, /incomplete Reaction/);
});

test('never examines every Reaction sharing the inclusive lower-bound stamp', async () => {
    const { run, clock, publication, metric } = projectionFixture();
    const executing = run.execute(seen([{ never: { 'show/menu/video1/focus': 'focused' }, within: [0, 10] }]));
    publication(14, 'focused');
    metric(1);
    publication(14, 'selected');
    metric(1);
    clock.advance(10 + DELIVERY_HORIZON_MS);
    assert.match((await executing).reason, /excluded state pattern matched/);
});

test('a Metric count failure during the last action fails the run', async () => {
    const { run, metric } = projectionFixture({ sink: { edit: async () => {
        metric(1);
        return 1;
    } } });
    assert.match((await run.execute(seen([{ edit: { id: 'last', command: 'stopDocument' } }]))).reason, /Metric declares 1/);
});

const decided = (run) => run.timeline.filter((entry) => entry.kind === 'assertion').map((entry) => entry.decidedAt);

test('a check after a key, a Recognition and an edit decides as soon as its Reaction arrives', async () => {
    const f = projectionFixture();
    const { run, clock, metric, topic } = f;
    const executing = run.execute(seen([
        { key: 'ENTER' },
        { expect: { 'show/menu/video1/focus': 'focused' } },
        { recognize: { modality: 'handPose', key: 'OPEN_PALM' } },
        { expect: { 'show/menu/video1/focus': 'selected' } },
        { edit: { id: 'e1', command: 'stopDocument' } },
        { expect: { editResults: { e1: { outcome: 'applied' } } } },
    ]));
    const arrivals = [];
    for (const [ref, published, payload] of [
        ['ENTER', topic(14), 'focused'],
        ['OPEN_PALM', topic(14), 'selected'],
        [editMessage(f.doc, { id: 'e1' }).topic, `${f.doc}/edit/result`, { id: 'e1', outcome: 'applied' }],
    ]) {
        await flush();
        clock.advance(20);
        run.record({ topic: published, payload: JSON.stringify(payload), at: clock.now(), retained: false });
        metric(1, clock.now() - 15, ref);
        arrivals.push(clock.now());
    }
    assert.deepEqual(await executing, { ok: true });
    assert.deepEqual(decided(run), arrivals);
});

test('a check whose pattern holds before its key still waits for the key\'s Reaction', async () => {
    const { run, clock, publication, metric } = projectionFixture();
    publication(14, 'focused', true);
    const executing = run.execute(seen([{ key: 'ENTER' }, { expect: { 'show/menu/video1/focus': 'focused' } }]));
    await flush();
    clock.advance(DELIVERY_HORIZON_MS + 20);
    await flush();
    assert.deepEqual(decided(run), []);
    publication(14, 'selected');
    metric(1, clock.now() - 1, 'ENTER');
    clock.advance(5000);
    assert.match((await executing).reason, /no state match/);
});

test('two presses of the same key each wait for their own Reaction', async () => {
    const { run, clock, publication, metric } = projectionFixture();
    const executing = run.execute(seen([
        { key: 'CURSOR_DOWN' },
        { expect: { 'show/menu/video1/focus': 'focused' } },
        { key: 'CURSOR_DOWN' },
        { expect: { 'show/menu/video1/focus': 'selected' } },
    ]));
    await flush();
    clock.advance(10);
    publication(14, 'focused');
    metric(1, clock.now() - 5, 'CURSOR_DOWN');
    await flush();
    clock.advance(10);
    await flush();
    assert.equal(decided(run).length, 1);
    publication(14, 'selected');
    metric(1, clock.now() - 5, 'CURSOR_DOWN');
    assert.deepEqual(await executing, { ok: true });
    assert.deepEqual(decided(run), [clock.now() - 10, clock.now()]);
});

test('a check whose input\'s Reaction never arrives says so', async () => {
    const { run, clock, metric } = projectionFixture();
    const executing = run.execute(seen([{ key: 'ENTER' }, { expect: { 'show/menu/video1/focus': 'focused' }, within: [0, 10] }]));
    await flush();
    metric(0, clock.now(), 'CURSOR_UP');
    clock.advance(10 + DELIVERY_HORIZON_MS);
    assert.match((await executing).reason, /step 2 \(expect\): the Reaction to ENTER never arrived within \[0, 10\] ms/);
});

test('a time-driven expect and never decide once the horizon passes their window, not before', async () => {
    const { run, clock, publication, metric } = projectionFixture();
    publication(14, 'focused', true);
    const start = clock.now();
    const executing = run.execute(seen([
        { never: { 'show/menu/video1/focus': 'selected' }, within: [0, 10] },
        { expect: { 'show/menu/video1/focus': 'sleeping' }, within: [5, 10] },
    ]));
    await flush();
    clock.advance(10 + DELIVERY_HORIZON_MS - 1);
    await flush();
    assert.deepEqual(decided(run), []);
    clock.advance(1);
    await flush();
    assert.deepEqual(decided(run), [start + 10 + DELIVERY_HORIZON_MS]);
    publication(14, 'sleeping');
    metric(1, start + 18);
    assert.deepEqual(await executing, { ok: true });
});

test('a Reaction older than the horizon fails the run as a late Reaction', async () => {
    const { run, clock, publication, metric } = projectionFixture();
    const executing = run.execute(seen([{ expect: { 'show/menu/video1/focus': 'focused' }, within: [0, 1000] }]));
    await flush();
    clock.advance(2 * DELIVERY_HORIZON_MS);
    await flush();
    publication(14, 'focused');
    metric(1, clock.now() - DELIVERY_HORIZON_MS - 100, 'ENTER');
    assert.match((await executing).reason, /late Reaction to ENTER: stamped \d+, received \d+, 600\.0 ms after its stamp/);
});

test('a quiet document wakes the check when the horizon passes, not at its deadline', async () => {
    const { run, clock, publication } = projectionFixture({ sink: { capture: () => clock.advance(10) } });
    publication(14, 'focused', true);
    const executing = run.execute(seen([{ capture: true }, { expect: { 'show/menu/video1/focus': 'focused' } }]));
    await flush();
    const start = clock.now();
    clock.advance(DELIVERY_HORIZON_MS);
    assert.deepEqual(await executing, { ok: true });
    assert.deepEqual(decided(run), [start + DELIVERY_HORIZON_MS]);
});

test('watch mode logs a failed check, plays on, and saves no capture', async () => {
    const checks = [];
    const inputs = [];
    const { run, clock, calls } = fixture({
        continueOnFailure: true,
        takeCaptures: false,
        onCheck: (check) => checks.push(check),
        onInput: (input) => inputs.push(input),
    });
    const executing = run.execute(seen([
        { expect: { 'body/red/focus': 'focused' }, within: [0, 10] },
        { key: 'ENTER' },
        { capture: true },
    ]));
    clock.advance(10 + DELIVERY_HORIZON_MS);
    await flush();
    assert.deepEqual(calls, [['press', 'ENTER']]);
    assert.equal(checks.length, 1);
    assert.match(checks[0].outcome.failure, /no state match/);
    assert.deepEqual(inputs.map(({ type, step }) => [type, step.key]), [['key', 'ENTER']]);
    const result = await executing;
    assert.equal(result.ok, false);
    assert.equal(result.failures.length, 1);
    assert.match(result.failures[0].reason, /^no state match/);
});

test('a watch replay takes no pixel sample and reports its pixel check unsampled, not passed or failed', async () => {
    const checks = [];
    const { run, calls } = fixture({
        pixelChecks: false,
        onCheck: (check) => checks.push(check),
        sink: { pixels: () => calls.push(['pixels']) },
    });
    assert.deepEqual(await run.execute(seen([{ pixels: { '10,10': '#ff0000' } }, { key: 'ENTER' }])), { ok: true });
    assert.deepEqual(calls, [['press', 'ENTER']]);
    assert.deepEqual(checks.map(({ type, outcome }) => [type, outcome.unsampled, outcome.failure]), [['pixels', true, undefined]]);
});

test('an abort interrupts a check and leaves the replay to be torn down', async () => {
    const controller = new AbortController();
    const { run } = fixture({ signal: controller.signal });
    const executing = run.execute(seen([{ expect: { 'body/red/focus': 'focused' } }]));
    controller.abort();
    await assert.rejects(executing, { name: 'AbortError' });
});

test('a watch replay skips captures, so it writes no files and holds before no capture', async () => {
    const dir = await mkdtemp(join(tmpdir(), 'ncl4-watch-'));
    try {
        const paced = [];
        const { run } = fixture({
            takeCaptures: false,
            beforeInput: ({ type }) => paced.push(type),
            sink: { capture: (file) => writeFile(join(dir, file), 'x') },
        });
        assert.deepEqual(await run.execute(seen([{ capture: true }, { key: 'ENTER' }])), { ok: true });
        assert.deepEqual(paced, ['key']);
        assert.deepEqual(await readdir(dir), []);
    } finally {
        await rm(dir, { recursive: true, force: true });
    }
});

test('a check after a fractional-ms input decides at once when its Reaction lands in the same whole millisecond', async () => {
    const edit = { id: 'e1', command: 'pauseDocument' };
    const f = projectionFixture({
        sink: {
            edit: async () => f.clock.now() + 0.6,
        },
    });
    const { run, clock, metric, topic } = f;
    const executing = run.execute(seen([
        { edit },
        { expect: { 'show/menu/video1/focus': 'focused' } },
        { expect: { editResults: { e1: { outcome: 'applied' } } } },
    ]));
    await flush();
    const wholeMs = Math.floor(clock.now());
    clock.advance(4);
    run.record({ topic: topic(14), payload: JSON.stringify('focused'), at: clock.now(), retained: false });
    run.record({ topic: `${f.doc}/edit/result`, payload: JSON.stringify({ id: 'e1', outcome: 'applied' }), at: clock.now(), retained: false });
    metric(2, wholeMs, editMessage(f.doc, edit).topic);
    const arrival = clock.now();
    assert.deepEqual(await executing, { ok: true });
    assert.deepEqual(decided(run), [arrival, arrival]);
});

test('an opening state expect after settle decides at once without waiting for the delivery horizon', async () => {
    const f = projectionFixture();
    const { run, clock, publication, metric } = f;
    const settling = run.settle({ from: 0, bundle: 'demo', player: 'p1', openingCanvases: [] });
    const stamp = clock.now();
    clock.advance(3);
    publication(14, 'focused');
    metric(1, stamp, `${f.doc.slice(0, f.doc.indexOf('/demo'))}/display/p1`);
    assert.deepEqual(await settling, { ok: true });
    clock.advance(1);
    const before = clock.now();
    assert.deepEqual(await run.execute(seen([{ expect: { 'show/menu/video1/focus': 'focused' } }])), { ok: true });
    assert.deepEqual(decided(run), [before]);
});

test('an opening never after settle keeps its full window from settle completion even when the last state was earlier', async () => {
    const f = projectionFixture();
    const { run, clock, publication, metric } = f;
    const settling = run.settle({ from: 0, bundle: 'demo', player: 'p1', openingCanvases: ['canvas'] });
    const stamp = clock.now();
    clock.advance(5);
    publication(14, 'focused');
    metric(1, stamp, `${f.doc.slice(0, f.doc.indexOf('/demo'))}/display/p1`);
    clock.advance(200);
    run.observe({ kind: 'stage', change: 'draw', path: 'canvas', at: clock.now() });
    assert.deepEqual(await settling, { ok: true });
    const settledWall = clock.now();
    const executing = run.execute(seen([{ never: { 'show/menu/video1/focus': 'selected' }, within: [0, 50] }]));
    await flush();
    clock.advance(50 + DELIVERY_HORIZON_MS - 1);
    await flush();
    assert.deepEqual(decided(run), []);
    clock.advance(1);
    assert.deepEqual(await executing, { ok: true });
    assert.deepEqual(decided(run), [settledWall + 50 + DELIVERY_HORIZON_MS]);
});
