import test from 'node:test';
import assert from 'node:assert/strict';
import { WatchRun, citations, defaultWatchScenarios, describeCheck, describeInput, groupInstructions, metaLine, runWatch } from '../src/watch.js';
import { fakeClock } from './fake-clock.js';

const scenario = (n) => ({
    id: `focus/0${n}`,
    name: `0${n}-moves`,
    bundle: 'focus',
    title: `Scenario ${n}`,
    tests: 'The cursor moves Focus (A.3.13 p.140, ADR focus).',
    steps: [
        { key: 'CURSOR_RIGHT', see: 'The outline moves to IMAGE 2.' },
        { expect: { 'body/blue/focus': 'focused' }, see: 'IMAGE 2 is focused.' },
    ],
});

function control() {
    const calls = [];
    let handler = () => {};
    const call = (name) => (value) => calls.push([name, value]);
    return {
        calls,
        onEvent: (fn) => { handler = fn; },
        emit: (event) => handler(event),
        begin: call('begin'),
        step: call('step'),
        line: call('line'),
        input: call('input'),
        check: call('check'),
        waiting: call('waiting'),
        end: call('end'),
        close: () => {},
    };
}

const printed = () => {
    const lines = [];
    return { lines, print: (line) => lines.push(line) };
};

test('Again replays the same Scenario, and Done ends the run', async () => {
    const window = control();
    const seen = [];
    let plays = 0;
    const runScenario = async (s) => {
        seen.push(s.id);
        if (plays++ === 0) {
            window.emit({ type: 'again' });
            return { result: { ok: true } };
        }
        setTimeout(() => window.emit({ type: 'done' }), 0);
        return { result: { ok: true } };
    };
    const { lines, print } = printed();
    const code = await runWatch({ scenarios: [scenario(1)], control: window, runScenario, clock: fakeClock(), print });
    assert.equal(code, 0);
    assert.deepEqual(seen, ['focus/01', 'focus/01']);
    assert.equal(lines.length, 1);
    assert.match(lines[0], /focus\/01 01-moves: 0 ✗/);
    assert.equal(window.calls.filter(([name]) => name === 'begin').length, 2);
});

test('Done skips the rest of a replay and moves on to the next Scenario', async () => {
    const window = control();
    const seen = [];
    const runScenario = async (s) => {
        seen.push(s.id);
        if (s.id === 'focus/01') {
            window.emit({ type: 'done' });
            return { result: { ok: true } };
        }
        setTimeout(() => window.emit({ type: 'done' }), 0);
        return { result: { ok: true } };
    };
    const { lines, print } = printed();
    const code = await runWatch({ scenarios: [scenario(1), scenario(2)], control: window, runScenario, clock: fakeClock(), print });
    assert.equal(code, 0);
    assert.deepEqual(seen, ['focus/01', 'focus/02']);
    assert.equal(lines.length, 1);
    assert.match(lines[0], /focus\/02 02-moves/);
});

test('an unsampled pixel check is logged as unsampled and leaves its line done', async () => {
    const window = control();
    const runScenario = async (s, { watch }) => {
        watch.setStart(1000);
        watch.onStep({ stepIndex: 1, type: 'pixels' });
        watch.onCheck({ stepIndex: 1, type: 'pixels', step: { pixels: { '10,10': '#ff0000' } }, outcome: { unsampled: true, at: 2000 } });
        setTimeout(() => window.emit({ type: 'done' }), 0);
        return { result: { ok: true } };
    };
    const { print } = printed();
    await runWatch({ scenarios: [scenario(1)], control: window, runScenario, clock: fakeClock(), print });
    const logged = window.calls.find(([name]) => name === 'check')[1];
    assert.equal(logged.sampled, false);
    assert.equal(logged.ok, true);
    assert.equal(window.calls.some(([name, value]) => name === 'line' && value.outcome === 'failed'), false);
});

test('a failed check is logged with its reason and the replay plays on', async () => {
    const window = control();
    const seen = [];
    const runScenario = async (s, { watch }) => {
        seen.push(s.id);
        if (s.id === 'focus/01') {
            watch.setStart(1000);
            watch.onStep({ stepIndex: 1, type: 'expect' });
            watch.onCheck({ stepIndex: 1, type: 'expect', step: s.steps[1], outcome: { failure: 'no state match', at: 14790 } });
            setTimeout(() => window.emit({ type: 'done' }), 0);
            return { result: { ok: false, failures: [{ step: 1, type: 'expect', reason: 'no state match' }] } };
        }
        setTimeout(() => window.emit({ type: 'done' }), 0);
        return { result: { ok: true } };
    };
    const { lines, print } = printed();
    const code = await runWatch({ scenarios: [scenario(1), scenario(2)], control: window, runScenario, clock: fakeClock(), print });
    assert.equal(code, 0);
    const failed = window.calls.find(([name, value]) => name === 'check' && value.ok === false);
    assert.deepEqual(failed[1], { at: 13.79, ok: false, sampled: true, what: 'expect body/blue/focus = "focused"', reason: 'no state match' });
    assert.deepEqual(window.calls.find(([name, value]) => name === 'line' && value.outcome === 'failed')[1], { index: 1, outcome: 'failed' });
    assert.deepEqual(seen, ['focus/01', 'focus/02']);
    assert.match(lines[0], /1 ✗/);
    assert.equal(lines.length, 2);
});

test('Watch instructions group consecutive steps that show the same thing', () => {
    const steps = ['a', 'a', 'b', 'a'].map((see) => ({ see }));
    assert.deepEqual(groupInstructions(steps), [
        { see: 'a', steps: [0, 1], last: 1 },
        { see: 'b', steps: [2], last: 2 },
        { see: 'a', steps: [3], last: 3 },
    ]);
});

test('the meta line carries the id and the citations from tests, with the whole sentence kept for the hover', () => {
    assert.equal(citations('Focus moves (A.3.13 p.140, ADR focus).'), 'A.3.13 p.140, ADR focus');
    assert.equal(metaLine(scenario(1)), 'focus/01 · A.3.13 p.140, ADR focus');
});

test('each input kind gets its own icon, and the remote screen names the source only for the generic icon', () => {
    const shown = (type, step) => {
        const { icon, line, screen } = describeInput(type, step);
        return { icon, line, screen };
    };
    assert.deepEqual(shown('key', { key: 'RED' }), { icon: '⌨️', line: 'key · RED', screen: 'RED' });
    assert.deepEqual(shown('recognize', { recognize: { modality: 'handPose', key: 'POINTING_UP' } }), { icon: '✋', line: 'hand pose · POINTING_UP', screen: 'POINTING_UP' });
    assert.deepEqual(shown('recognize', { recognize: { modality: 'voice', key: 'repeat' } }), { icon: '🎤', line: 'voice · "repeat"', screen: '"repeat"' });
    assert.deepEqual(shown('recognize', { recognize: { modality: 'gaze', key: 'OPTION_C' } }), { icon: '✳️', line: 'gaze · OPTION_C', screen: 'gaze · OPTION_C' });
    assert.deepEqual(shown('edit', { edit: { command: 'addNode', parentId: 'poll' } }), { icon: '📡', line: 'broadcast edit · addNode → poll', screen: 'addNode → poll' });
});

test('each check is logged as its kind and pattern, a never with its window', () => {
    assert.equal(describeCheck('expect', { expect: { 'quiz/menu/presentationEvent/state': 'occurring' } }), 'expect quiz/menu/presentationEvent/state = "occurring"');
    assert.equal(describeCheck('never', { never: { 'quiz/menu/presentationEvent/state': 'occurring' }, within: [0, 1500] }), 'never quiz/menu/presentationEvent/state = "occurring" for 1500 ms');
    assert.equal(describeCheck('expect', { expect: { stage: { red: { geometry: { left: '2%' } } } } }), 'expect stage red {"geometry": {"left": "2%"}}');
    assert.equal(describeCheck('pixels', { pixels: { '714,100': '#000080' } }), 'pixels 714,100 #000080');
});

test('a replay the harness could not finish logs why and still counts the checks that failed before', async () => {
    const window = control();
    const runScenario = async (s, { watch }) => {
        watch.onStep({ stepIndex: 0, type: 'key' });
        setTimeout(() => window.emit({ type: 'done' }), 0);
        return { result: { ok: false, reason: 'step 1 (key): the Player closed', failures: [{ step: 0 }, { step: 1 }] } };
    };
    const { lines, print } = printed();
    await runWatch({ scenarios: [scenario(1)], control: window, runScenario, clock: fakeClock(), print });
    assert.deepEqual(window.calls.find(([name]) => name === 'check')[1], { at: 0, ok: false, what: 'the replay stopped', reason: 'step 1 (key): the Player closed' });
    assert.deepEqual(window.calls.find(([name]) => name === 'line')[1], { index: 0, outcome: 'failed' });
    assert.match(lines[0], /2 ✗/);
});

test('with no selection watch plays the enabled tv-* Scenarios only', () => {
    const list = [
        { bundle: 'focus' },
        { bundle: 'tv-shopping' },
        { bundle: 'tv-poll', disabled: 'waits for a device (#700)' },
        { bundle: 'tv-quiz' },
    ];
    assert.deepEqual(defaultWatchScenarios(list), [{ bundle: 'tv-shopping' }, { bundle: 'tv-quiz' }]);
});

test('picking Normal mid-wait at Fast lengthens the wait to the new pace instead of sending at once', async () => {
    const window = control();
    const clock = fakeClock();
    const watch = new WatchRun({ control: window, clock });
    watch.begin(scenario(1), '1 of 1');
    window.emit({ type: 'speed', speed: 'fast' });
    let sent = false;
    const holding = watch.beforeInput({ type: 'key', step: { key: 'ENTER' } }).then(() => { sent = true; });
    clock.advance(200);
    window.emit({ type: 'speed', speed: 'normal' });
    await new Promise((resolve) => setImmediate(resolve));
    assert.equal(sent, false);
    assert.deepEqual(window.calls.filter(([name]) => name === 'waiting').at(-1)[1], { kind: 'input', ms: 1300 });
    clock.advance(1300);
    await holding;
    assert.equal(sent, true);
});

test('picking Fast mid-wait at Normal sends at once when Fast\'s pace has already passed', async () => {
    const window = control();
    const clock = fakeClock();
    const watch = new WatchRun({ control: window, clock });
    watch.begin(scenario(1), '1 of 1');
    let sent = false;
    const holding = watch.beforeInput({ type: 'key', step: { key: 'ENTER' } }).then(() => { sent = true; });
    clock.advance(500);
    window.emit({ type: 'speed', speed: 'fast' });
    await holding;
    assert.equal(sent, true);
});
