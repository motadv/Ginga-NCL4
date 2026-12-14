import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { timelineTable, writeRun } from '../src/timeline.js';

test('the readable Timeline puts every entry on one line, in ms from the run start', () => {
    const table = timelineTable([
        { kind: 'action', at: 1000, step: 0, type: 'publish', topic: 'aop/svc/currentApp', payload: 'focus', retain: true },
        { kind: 'broker', at: 1012.5, topic: 'aop/svc/focus/doc/red/presentationEvent/actionNotification', payload: '{"action":"START"}', retained: false },
        { kind: 'step', at: 1013, step: 1, type: 'wait', outcome: 'matched', entry: 1 },
        { kind: 'step', at: 3013, step: 3, type: 'wait', outcome: 'timeout', reason: 'step 4 (wait): no message on x within 2000 ms' },
    ], 1000);
    assert.equal(table, [
        '    +ms  who      what',
        '    0.0  harness  publish aop/svc/currentApp (retained) focus',
        '   12.5  broker   aop/svc/focus/doc/red/presentationEvent/actionNotification {"action":"START"}',
        '   13.0  runner   step 2 wait: matched #2',
        ' 2013.0  runner   step 4 wait: timeout: step 4 (wait): no message on x within 2000 ms',
        '',
    ].join('\n'));
});

test("the readable Timeline names the Player as the sender of its reports, and shows a browser key", () => {
    const table = timelineTable([
        { kind: 'action', at: 0, step: 0, type: 'key', key: 'CURSOR_DOWN', via: 'browser' },
        { kind: 'broker', at: 3, topic: 'aop/svc/focus/doc/keyEvent/stateNotification', payload: '{"key":"CURSOR_DOWN"}', retained: false, from: 'player' },
        { kind: 'broker', at: 5, topic: 'aop/svc/focus/doc/focus', payload: '{"path":"green"}', retained: true },
    ], 0);
    assert.equal(table, [
        '    +ms  who      what',
        '    0.0  harness  key CURSOR_DOWN in the browser',
        '    3.0  player   aop/svc/focus/doc/keyEvent/stateNotification {"key":"CURSOR_DOWN"}',
        '    5.0  broker   aop/svc/focus/doc/focus (retained) {"path":"green"}',
        '',
    ].join('\n'));
});

test('the readable Timeline labels a step inside a repeat with its round, and shows a forbid window that ended clean', () => {
    const table = timelineTable([
        { kind: 'action', at: 0, step: 1, place: '2.1, round 2 of 3', type: 'key', key: 'CURSOR_RIGHT', via: 'browser' },
        { kind: 'step', at: 4, step: 1, place: '2.2, round 2 of 3', type: 'wait', outcome: 'matched', entry: 7 },
        { kind: 'step', at: 1004, step: 2, type: 'forbid', outcome: 'clean' },
    ], 0);
    assert.equal(table, [
        '    +ms  who      what',
        '    0.0  harness  key CURSOR_RIGHT in the browser (step 2.1, round 2 of 3)',
        '    4.0  runner   step 2.2, round 2 of 3 wait: matched #8',
        ' 1004.0  runner   step 3 forbid: clean',
        '',
    ].join('\n'));
});

test('the readable Timeline shows stage changes, and the Player console, probes and captures', () => {
    const start = (path) => ({ kind: 'broker', topic: `aop/svc/focus/doc/${path}/presentationEvent/actionNotification`, payload: JSON.stringify({ action: 'START', payload: { path } }), retained: false });
    const table = timelineTable([
        { ...start('red'), at: 10 },
        { kind: 'stage', at: 12, change: 'attach', path: 'red' },
        { kind: 'stage', at: 31.25, change: 'draw', path: 'red' },
        { kind: 'stage', at: 40, change: 'style', path: 'red', style: 'outline: red solid 2px' },
        { kind: 'stage', at: 41, change: 'draw', path: 'shared/x' },
        { kind: 'console', at: 50, level: 'error', text: 'TypeError: x is undefined' },
        { kind: 'probe', at: 60, step: 3, file: 'probe-1.json', mediaCount: 2 },
        { kind: 'capture', at: 70, step: 4, place: '5.1, round 1 of 2', file: 'capture-1.png' },
        { kind: 'stage', at: 80, change: 'detach', path: 'red' },
    ], 0);
    assert.equal(table, [
        '    +ms  who      what',
        '   10.0  broker   aop/svc/focus/doc/red/presentationEvent/actionNotification {"action":"START","payload":{"path":"red"}}',
        '   12.0  stage    red attached',
        '   31.3  stage    red drawn',
        '   40.0  stage    red style: outline: red solid 2px',
        '   41.0  stage    shared/x drawn',
        '   50.0  console  error: TypeError: x is undefined',
        '   60.0  harness  probe of 2 media into probe-1.json',
        '   70.0  harness  capture into capture-1.png (step 5.1, round 1 of 2)',
        '   80.0  stage    red removed',
        '',
    ].join('\n'));
});

test("the readable Timeline shows a Metric as the Engine's, where it arrived, with its cause, stamps and work counts", () => {
    const table = timelineTable([
        { kind: 'broker', at: 1003.5, topic: 'aop/svc/focus/doc/focus', payload: '{"path":"blue"}', retained: false },
        { kind: 'metric', at: 1005.5, app: 'focus', metric: 'reaction', ref: 'CURSOR_DOWN', now: 1000, startedAt: 1001, steppedAt: 1003, endedAt: 1004, messages: 2 },
    ], 1000);
    assert.equal(table, [
        '    +ms  who      what',
        '    3.5  broker   aop/svc/focus/doc/focus {"path":"blue"}',
        '    5.5  engine   metric reaction of CURSOR_DOWN in focus: now +0.0, startedAt +1.0, steppedAt +3.0, endedAt +4.0, messages 2',
        '',
    ].join('\n'));
});

test("the readable Timeline shows a step's label on its line, and a probe assertion's outcome with what it saw or why it failed", () => {
    const table = timelineTable([
        { kind: 'action', at: 0, step: 0, label: 'Focus moves right', type: 'key', key: 'CURSOR_RIGHT', via: 'browser' },
        { kind: 'step', at: 4, step: 1, path: '2.1', place: '2.1, round 1 of 2', label: 'Focus reaches blue', type: 'wait', outcome: 'matched', entry: 0 },
        { kind: 'probe', at: 5, step: 2, file: 'probe-1.json', mediaCount: 2 },
        { kind: 'assertion', at: 5, step: 2, label: 'blue alone carries the highlight', type: 'probe', outcome: 'pass', observed: { blue: { highlight: { color: 'white' } }, red: 'absent' } },
        { kind: 'assertion', at: 6, step: 3, type: 'probe', outcome: 'fail', observed: { red: 'absent' }, reason: 'step 4 (probe): red is not on the stage' },
        { kind: 'state', at: 7, receivedAt: 8, ref: 'ENTER', state: { editResults: {}, 'body/red/focus': 'selected' } },
        { kind: 'assertion', at: 7, decidedAt: 8.5, step: 4, type: 'expect', outcome: 'pass', observed: { 'body/red/focus': 'selected' } },
    ], 0);
    assert.equal(table, [
        '    +ms  who      what',
        '    0.0  harness  key CURSOR_RIGHT in the browser — Focus moves right',
        '    4.0  runner   step 2.1, round 1 of 2 wait: matched #1 — Focus reaches blue',
        '    5.0  harness  probe of 2 media into probe-1.json',
        '    5.0  runner   step 3 probe assertion: pass {"blue":{"highlight":{"color":"white"}},"red":"absent"} — blue alone carries the highlight',
        '    6.0  runner   step 4 probe assertion: fail: step 4 (probe): red is not on the stage',
        '    7.0  state    document state after ENTER (1 wire paths, 0 edit results), received +8.0',
        '    7.0  runner   step 5 expect assertion, decided +8.5: pass {"body/red/focus":"selected"}',
        '',
    ].join('\n'));
});

test('the readable Timeline shows how many reads a held probe took, and nothing for one that matched on its first', () => {
    const table = timelineTable([
        { kind: 'probe', at: 5, step: 0, file: 'probe-1.json', mediaCount: 2, reads: 1 },
        { kind: 'probe', at: 312, step: 1, file: 'probe-2.json', mediaCount: 3, reads: 4 },
    ], 0);
    assert.equal(table, [
        '    +ms  who      what',
        '    5.0  harness  probe of 2 media into probe-1.json',
        '  312.0  harness  probe of 3 media into probe-2.json, after 4 reads',
        '',
    ].join('\n'));
});

test("the readable Timeline names a due timer's Reaction by its timer and owner", () => {
    const table = timelineTable([
        { kind: 'metric', at: 1005.5, app: 'focus', metric: 'reaction', ref: { timer: 'link-delay', owner: 'menu/l3' }, startedAt: 1001, endedAt: 1004 },
    ], 1000);
    assert.equal(table, [
        '    +ms  who      what',
        '    5.5  engine   metric reaction of link-delay timer of menu/l3 in focus: startedAt +1.0, endedAt +4.0',
        '',
    ].join('\n'));
});

test('the saved Timeline orders the Launcher and Player stamps without breaking a step reference', async (t) => {
    const dir = await mkdtemp(join(tmpdir(), 'ncl-timeline-'));
    t.after(() => rm(dir, { recursive: true, force: true }));
    await writeRun(dir, {
        scenario: 'focus/06', bundle: 'focus', startedAt: 100, result: { ok: true }, probes: [],
        timeline: [
            { kind: 'broker', at: 110, topic: 'currentApp', payload: 'focus' },
            { kind: 'launch-publish', at: 105, app: 'focus' },
            { kind: 'player-publish', at: 116, key: 'ENTER', topic: 'keyEvent/stateNotification' },
            { kind: 'player-key', at: 115, key: 'ENTER' },
            { kind: 'step', at: 118, step: 0, type: 'wait', outcome: 'matched', entry: 0 },
        ],
    });

    const { timeline } = JSON.parse(await readFile(join(dir, 'timeline.json'), 'utf8'));
    assert.deepEqual(timeline.map(({ kind }) => kind), ['launch-publish', 'broker', 'player-key', 'player-publish', 'step']);
    assert.equal(timeline.at(-1).entry, 1);
    const readable = await readFile(join(dir, 'timeline.txt'), 'utf8');
    assert.match(readable, /launcher +publish currentApp focus/);
    assert.match(readable, /player +keydown ENTER.*\n.*player +publish ENTER/);
    assert.match(readable, /wait: matched #2/);
});
