import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createStateAdapter, createBrokerDecoder } from '../src/state.js';

const golden = (name) => JSON.parse(readFileSync(new URL(`../../engine/wire/testdata/${name}.json`, import.meta.url)));
const reaction = golden('reaction');
const doc = `aop/${reaction.service}/${reaction.app}/doc`;
const svc = `aop/${reaction.service}`;
const message = (topic, payload, fields = {}) => ({ topic, payload: payload === undefined ? '' : JSON.stringify(payload), at: 300, ...fields });
const metric = (messages, fields = {}) => message(`${svc}/metrics`, { ...golden('reaction-metric'), app: reaction.app, now: 200, messages, ...fields });

test('a Reaction appears once, at Kernel now, with state and edit results but no actions', () => {
    const changes = [];
    const adapter = createStateAdapter({ doc, svc, emit: (entry) => changes.push(entry) });
    for (const publication of reaction.published) adapter.record(message(publication.topic, publication.payload));
    assert.deepEqual(changes, []);
    adapter.record(metric(reaction.published.length));
    assert.equal(changes.length, 1);
    assert.equal(changes[0].at, 200);
    assert.equal(changes[0].receivedAt, 300);
    assert.equal(changes[0].state['show/menu/video1/presentationEvent/state'], 'occurring');
    assert.equal(changes[0].state['show/menu/video1/zIndex/attributionEvent/value'], 2);
    assert.equal(changes[0].state.editResults['7'].outcome, 'applied');
    assert.equal(changes[0].state['show/menu/video1/presentationEvent/actionNotification'], undefined);
});

test('retained state is immediate, clears remove keys, and an app switch drops state and pending changes', () => {
    const adapter = createStateAdapter({ doc, svc, emit() {} });
    const topic = `${doc}/show/menu/video1/focus`;
    adapter.record(message(topic, 'focused', { retained: true }));
    assert.equal(adapter.state['show/menu/video1/focus'], 'focused');
    adapter.record(message(topic));
    adapter.record(metric(1));
    assert.equal(adapter.state['show/menu/video1/focus'], undefined);
    adapter.record(message(topic, 'selected'));
    adapter.record(message(`${svc}/currentApp`, undefined, { payload: 'other' }));
    adapter.record(metric(1));
    assert.deepEqual(adapter.state, { editResults: {} });
    adapter.record(message(`${svc}/currentApp`, undefined, { payload: reaction.app }));
    adapter.record(metric(0));
    assert.equal(adapter.failure, undefined);
});

test('missing messages reject the whole Reaction while reports and canvas do not count', () => {
    const adapter = createStateAdapter({ doc, svc, emit() {} });
    adapter.record(message(`${doc}/show/menu/video1/presentationEvent/eventNotification`, { transition: 'stops' }));
    adapter.record(message(`${doc}/show/menu/video1/canvas`, { ops: [] }));
    adapter.record(message(`${doc}/show/menu/video1/presentationEvent/state`, 'sleeping'));
    adapter.record(metric(2));
    assert.match(adapter.failure, /received 1 messages, Metric declares 2/);
    assert.deepEqual(adapter.state, { editResults: {} });
});

test('the harness decodes nested reports and canvases against the same node list', () => {
    const decoder = createBrokerDecoder({ doc, svc });
    decoder.decode(message(`${doc}/nodes`, reaction.published[0].payload, { retained: true }));
    const report = decoder.decode(message(`${doc}/show/menu/video1/presentationEvent/displayNotification`, golden('display-began')));
    assert.equal(report.report.path, 'menu/video1');
    assert.equal(report.report.event, 'presentationEvent');
    assert.equal(report.report.report, 'displayBegan');
    const canvas = decoder.decode(message(`${doc}/show/menu/video1/canvas`, { ops: [] }));
    assert.equal(canvas.messages[0].kind, 'canvas');
    assert.equal(canvas.messages[0].path, 'menu/video1');
    assert.equal(canvas.projection, false);
    assert.equal(decoder.decode(message(`${doc}/show/unknown/presentationEvent/displayNotification`, golden('display-began'))).report, undefined);
});
