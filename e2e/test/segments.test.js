import test from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createRun } from '../src/run.js';
import { measurePaths } from '../src/segments.js';
import { stackConfig } from '../src/stack.js';
import { keyReport } from '../../player/src/transport/reports.js';

const config = stackConfig(fileURLToPath(new URL('../..', import.meta.url)));
const { servicePrefix: svc, metricsTopic, displayTopic } = config;
const doc = config.docPrefix('app');

function harness() {
    const run = createRun({ vars: { doc, svc } });
    const metric = (span, at, rest) => run.record({
        at, topic: metricsTopic, payload: JSON.stringify({ app: 'app', kind: span, ...rest }),
    });
    const reaction = (ref, now, steppedAt, endedAt, at, messages = 2) => metric('reaction', at, {
        ref, now, startedAt: now + 1, steppedAt, endedAt,
        messages, linksChecked: 1, linksFired: 1, transitions: 3, followUps: 1,
    });
    const samples = () => measurePaths({ scenario: 'app/01', bundle: 'app', timeline: run.timeline }, { doc, svc, displayTopic });
    return { ...run, metric, reaction, samples };
}

test('opening ends at the last started media drawn and uses Player arrivals instead of tap times', () => {
    const { observe, record, metric, reaction, samples } = harness();
    observe({ kind: 'player-ready', at: 95, player: 'p' });
    observe({ kind: 'launch-request', at: 100 });
    observe({ kind: 'launch-publish', at: 105 });
    metric('load', 125, { startedAt: 110, fetchedAt: 116, parsedAt: 119, validatedAt: 121, boundAt: 122, endedAt: 123 });

    const nodes = JSON.stringify(['first', 'last'].map((id) => ({ id, type: 'media', mime: 'image/png' })));
    record({ at: 126, topic: doc + '/nodes', payload: nodes });
    observe({ kind: 'player-receive', at: 126, topic: doc + '/nodes', payload: nodes });
    for (const [path, receive, attach, tap] of [['first', 130, 133, 143], ['last', 132, 135, 145]]) {
        const topic = doc + '/' + path + '/presentationEvent/actionNotification';
        const payload = JSON.stringify({ action: 'start' });
        observe({ kind: 'player-receive', at: receive, topic, payload });
        observe({ kind: 'stage', at: attach, path, change: 'attach' });
        record({ at: tap, topic, payload });
    }
    reaction(displayTopic('p'), 123, 127, 140, 147);
    observe({ kind: 'stage', at: 152, path: 'first', change: 'draw' });
    const topic = doc + '/last/canvas';
    const payload = '{"ops":[]}';
    record({ at: 149, topic, payload });
    reaction({ timer: 'post', owner: 'last' }, 148, 149, 150, 151, 1);
    observe({ kind: 'player-receive', at: 150, topic, payload });
    observe({ kind: 'stage', at: 155, path: 'last', change: 'draw' });
    observe({ kind: 'settled', at: 156 });
    assert.deepEqual(samples().map(({ path, segment, from, to }) => [path, segment, from, to]), [
        ['open', 'harness→launcher', 100, 105],
        ['open', 'launcher→broker→engine', 105, 110],
        ['open', 'load:fetch', 110, 116],
        ['open', 'load:parse', 116, 119],
        ['open', 'load:rules', 119, 121],
        ['open', 'load:bind', 121, 123],
        ['open', 'engine:wait', 123, 124],
        ['open', 'engine:kernel', 124, 127],
        ['open', 'engine:publish', 127, 140],
        ['open', 'engine→broker→player', 127, 132],
        ['open', 'player→stage', 132, 135],
        ['open', 'stage→drawn', 135, 155],
        ['open', 'total', 100, 155],
    ]);
    assert.deepEqual(samples().at(-1), {
        scenario: 'app/01', path: 'open', input: 'app', step: null, segment: 'total', from: 100, to: 155, ms: 55,
        messages: 2, linksChecked: 1, linksFired: 1, transitions: 3, followUps: 1,
    });
});

test('a repeated key matches its press even when the previous release is still in flight', () => {
    const { observe, record, reaction, samples } = harness();
    observe({ kind: 'launch-request', at: 100 });
    for (const [step, at] of [[0, 200], [1, 202]]) {
        observe({ kind: 'action', type: 'key', key: 'ENTER', step, at });
        observe({ kind: 'player-key', key: 'ENTER', at: at + 0.1 });
        observe({ kind: 'player-publish', key: 'ENTER', at: at + 0.2 });
    }
    for (const [type, at, messages] of [['press', 204, 1], ['release', 210, 0], ['press', 216, 3]]) {
        record({ topic: doc + '/keyEvent/eventNotification', payload: JSON.stringify(keyReport('ENTER', type)), at });
        reaction('ENTER', at, at + 2, at + 2, at + 3, messages);
    }
    assert.deepEqual(samples().filter(({ segment }) => segment === 'total').map(({ step, messages }) => [step, messages]), [[1, 1], [2, 3]]);
});

test('an absent Metric leaves measured Segments and millisecond precision preserves same-tick counts', () => {
    const { observe, metric, samples } = harness();
    observe({ kind: 'launch-request', at: 100.3 });
    observe({ kind: 'launch-publish', at: 105.4 });
    observe({ kind: 'action', type: 'key', key: 'ENTER', step: 0, at: 200 });
    observe({ kind: 'player-key', key: 'ENTER', at: 201 });
    observe({ kind: 'player-publish', key: 'ENTER', at: 202 });
    const topic = doc + '/edit';
    observe({ kind: 'action', type: 'edit', topic, payload: '{"id":"move"}', step: 1, at: 230.4 });
    metric('reaction', 231, { ref: topic, now: 230, startedAt: 230, steppedAt: 230, endedAt: 230, messages: 2 });
    const rows = samples();
    assert.deepEqual(rows.slice(0, 2).map(({ segment, from, to }) => [segment, from, to]), [
        ['harness→launcher', 100, 105], ['page:key', 201, 202],
    ]);
    assert.deepEqual(rows.filter(({ segment }) => segment === 'total').map(({ path, ms, messages }) => [path, ms, messages]), [['edit', 0, 2]]);
});

test('each input without a stage change ends after the Kernel and carries its own work counts', () => {
    const { observe, reaction, samples } = harness();
    observe({ kind: 'launch-request', at: 100 });
    observe({ kind: 'action', type: 'key', key: 'ENTER', step: 0, at: 200 });
    observe({ kind: 'player-key', key: 'ENTER', at: 201 });
    observe({ kind: 'player-publish', key: 'ENTER', at: 202 });
    reaction('ENTER', 204, 206, 207, 208, 1);
    reaction('ENTER', 209, 212, 212, 213, 0);
    observe({ kind: 'action', type: 'recognize', payload: '{"key":"OPEN_PALM"}', step: 1, at: 220 });
    reaction('OPEN_PALM', 221, 224, 225, 226, 3);
    const topic = doc + '/edit';
    reaction(topic, 231, 235, 236, 238, 4);
    observe({ kind: 'action', type: 'edit', topic, payload: '{"id":"move"}', step: 2, at: 230 });
    const rows = samples();
    assert.deepEqual(rows.filter(({ segment }) => segment === 'total').map(({ path, input, step, from, to, messages }) =>
        [path, input, step, from, to, messages]), [
        ['key', 'ENTER', 1, 201, 206, 1],
        ['recognize', 'OPEN_PALM', 2, 220, 224, 3],
        ['edit', 'move', 3, 230, 235, 4],
    ]);
    assert.deepEqual(rows.filter(({ segment }) => segment.includes('→broker→')).map(({ segment, from, to }) =>
        [segment, from, to]), [
        ['page→broker→engine', 202, 204],
        ['harness→broker→engine', 220, 221],
        ['harness→broker→engine', 230, 231],
    ]);
});
