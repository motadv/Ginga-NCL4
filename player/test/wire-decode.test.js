import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createWire } from '../src/transport/wire.js';

const example = (file) => JSON.parse(readFileSync(new URL(`../../engine/wire/testdata/${file}`, import.meta.url), 'utf8'));
const reaction = example('reaction.json');
const doc = `aop/${reaction.service}/${reaction.app}/doc`;

function wireOnMessages() {
    const messages = [];
    const wire = createWire({ doc, receive: (message) => messages.push(message) });
    const send = (topic, payload, retained = false) => wire.receive(topic, payload === undefined ? '' : JSON.stringify(payload), { retained });
    return { wire, messages, send };
}

test('the reaction golden supplies typed values, occurrence, focus and actions to the Scene', () => {
    const { send, messages } = wireOnMessages();
    for (const p of reaction.published) send(p.topic, p.payload);
    const start = messages.find((m) => m.kind === 'target' && m.target.restart);
    assert.equal(start.path, 'menu/video1');
    assert.equal(start.target.occurrence, 3);
    assert.equal(start.target.media.src, 'media/clip.mp4');
    assert.equal(start.target.media.path, 'menu/video1');
    assert.equal(start.target.media.anchor, 'chorus');
    assert.deepEqual(start.target.media.properties.left, { fraction: 0.1, px: 20 });
    assert.equal(start.target.playhead, 4.2);
    assert.ok(messages.some((m) => m.kind === 'fonts' && m.fonts[0]?.family === 'Tiresias'));
    assert.ok(messages.some((m) => m.kind === 'target' && m.target.state === 'FROZEN'));
    assert.ok(messages.some((m) => m.kind === 'target' && m.target.preparationPaused === true));
});

function mediaWire() {
    const f = wireOnMessages();
    f.send(`${doc}/nodes`, [{ id: 'show', type: 'body' }, { id: 'v', type: 'media', mime: 'video/mp4', src: 'v.mp4' }]);
    return f;
}

test('retained states and values prepare a late subscriber without starting it or rebuilding a held frame', () => {
    const { send, messages } = mediaWire();
    send(`${doc}/show/v/visible/attributionEvent/value`, false);
    send(`${doc}/show/v/freeze/attributionEvent/value`, true);
    send(`${doc}/show/v/presentationEvent/state`, 'occurring');
    send(`${doc}/show/v/preparationEvent/prepared`, true);
    assert.ok(messages.every((m) => !m.target?.media && !m.target?.prepared));
    send(`${doc}/show/v/presentationEvent/actionNotification`, { action: 'start' });
    const start = messages.at(-1);
    assert.deepEqual(start.target.media.properties, { visible: false, freeze: true });
    assert.equal(start.target.occurrence, 0);
    assert.equal(start.target.playhead, undefined);
});

test('retained values that arrive before the node list still reach the media it starts', () => {
    const { send, messages } = wireOnMessages();
    send(`${doc}/show/v/width/attributionEvent/value`, { fraction: 1, px: 1280 }, true);
    send(`${doc}/show/v/zIndex/attributionEvent/value`, 2, true);
    send(`${doc}/nodes`, [{ id: 'show', type: 'body' }, { id: 'v', type: 'media', mime: 'text/html', src: 'v.html' }], true);
    send(`${doc}/show/v/presentationEvent/actionNotification`, { action: 'start' });
    assert.deepEqual(messages.at(-1).target.media.properties, { width: { fraction: 1, px: 1280 }, zIndex: 2 });
});

test('a currentTime value seeks, a normal value changes properties and a released preparation drops its buffer', () => {
    const { send, messages } = mediaWire();
    send(`${doc}/show/v/currentTime/attributionEvent/value`, 12.5);
    assert.deepEqual(messages.at(-1).target, { seek: 12.5 });
    send(`${doc}/show/v/zIndex/attributionEvent/value`, 4);
    assert.deepEqual(messages.at(-1).target, { properties: { zIndex: 4 } });
    send(`${doc}/show/v/preparationEvent/prepared`, false);
    assert.deepEqual(messages.at(-1).target, { prepared: null });
});

test('focus follows each node flag and redraws when its resolved highlight values change (A.3.13 pp.140–141)', () => {
    const { send, messages } = mediaWire();
    for (const [name, value] of Object.entries({ focusBorderColor: 'blue', selBorderColor: 'green', focusBorderWidth: 3,
        focusBorderTransparency: 0.3, focusSrc: 'focus.png', focusSelSrc: 'selected.png' })) {
        send(`${doc}/show/v/${name}/attributionEvent/value`, value);
    }
    send(`${doc}/show/v/focus`, 'focused');
    assert.deepEqual(messages.at(-1).focus, { path: 'v', state: 'focused', borderColor: 'blue', borderWidth: 3,
        borderTransparency: 0.3, src: 'focus.png' });
    send(`${doc}/show/v/focus`, 'selected');
    assert.equal(messages.at(-1).focus.src, 'selected.png');
    send(`${doc}/show/v/selBorderColor/attributionEvent/value`, 'red');
    assert.equal(messages.at(-1).focus.borderColor, 'red');
    send(`${doc}/show/v/focus`);
    assert.equal(messages.at(-1).focus, null);
});

test('the node topic golden resolves child nodes, properties and anchors against the node list', () => {
    const golden = example('node-topics.json');
    const { send, messages } = wireOnMessages();
    send(`${golden.doc}/nodes`, golden.nodes);
    for (const [path, interfaces] of Object.entries(golden.interfaces ?? {})) send(`${golden.doc}/${path}/interfaces`, interfaces);
    for (const { topic, parts } of golden.topics.filter((t) => t.parts.leaf === 'actionNotification')) {
        send(topic, { action: 'start', from: 4.2 });
        const message = messages.at(-1);
        assert.equal(message.path, 'menu/video1');
        const media = message.target.media ?? message.target.prepared;
        assert.equal(media.anchor, parts.interface ?? '');
        assert.equal(media.from, 4.2);
    }
    const before = messages.length;
    for (const { topic } of golden.rejected) send(topic, { action: 'start' });
    send(`${doc}/show/menu/video1/presentationEvent/actionNotification`, 'not json');
    assert.equal(messages.length, before);
});

test('event-named properties and areas follow the interface list across node edits and app reset', () => {
    const { wire, send, messages } = mediaWire();
    send(`${doc}/show/v/interfaces`, [{ id: 'selectionEvent', kind: 'area' }, { id: 'attributionEvent', kind: 'property' }]);
    send(`${doc}/show/v/attributionEvent/attributionEvent/value`, 'custom');
    assert.deepEqual(messages.at(-1).target.properties, { attributionEvent: 'custom' });
    send(`${doc}/nodes`, [{ id: 'show', type: 'body' }, { id: 'v', type: 'media', mime: 'video/mp4', src: 'v.mp4' }]);
    send(`${doc}/show/v/selectionEvent/presentationEvent/actionNotification`, { action: 'start' });
    assert.equal(messages.at(-1).target.media.anchor, 'selectionEvent');
    send(`${doc}/show/v/interfaces`, []);
    const before = messages.length;
    send(`${doc}/show/v/selectionEvent/presentationEvent/actionNotification`, { action: 'start' });
    assert.equal(messages.length, before);
    wire.reset();
    send(`${doc}/nodes`, [{ id: 'show', type: 'body' }, { id: 'v', type: 'media', mime: 'video/mp4', src: 'v.mp4' }]);
    send(`${doc}/show/v/selectionEvent/presentationEvent/actionNotification`, { action: 'start' });
    assert.equal(messages.length, before);
});

test('removing nodes and switching apps drops cached values, occurrences, focus and buffers', () => {
    const { wire, send, messages } = mediaWire();
    send(`${doc}/show/v/presentationEvent/occurrences`, 7);
    assert.equal(wire.pathFor('v'), 'show/v');
    send(`${doc}/nodes`, []);
    assert.ok(messages.some((m) => m.path === 'v' && m.target?.prepared === null));
    wire.reset();
    send(`${doc}/nodes`, [{ id: 'v', type: 'media', mime: 'video/mp4', src: 'other.mp4' }]);
    send(`${doc}/v/presentationEvent/actionNotification`, { action: 'start' });
    assert.equal(messages.at(-1).target.occurrence, 0);
    assert.deepEqual(messages.at(-1).target.media.properties, {});
});

test('canvas batches and reads follow the per-node topic golden (ADR nclua)', () => {
    const golden = example('canvas-topics.json');
    const messages = [];
    const canvas = createWire({ doc: `aop/${golden.service}/${golden.app}/doc`, receive: (message) => messages.push(message) });
    const input = (topic, payload) => canvas.receive(topic, JSON.stringify(payload));
    input(`aop/${golden.service}/${golden.app}/doc/nodes`, [{ id: 'show', type: 'body' }, { id: golden.node, type: 'media' }]);
    input(golden.drawing, example('canvas.json'));
    assert.deepEqual(messages.at(-1).batch, example('canvas.json'));
    assert.equal(messages.at(-1).path, golden.node);
    input(golden.read, example('canvas-read.json'));
    assert.deepEqual(messages.at(-1).read, example('canvas-read.json'));
    const before = messages.length;
    input(golden.answer, example('canvas-answer.json'));
    input('aop/svc/app/doc/menu%2Flua/canvas', example('canvas.json'));
    assert.equal(messages.length, before);
});

test('a late subscriber presents an occurring media on the next seek, while subscription alone stays blank', () => {
    const { send, messages } = mediaWire();
    send(`${doc}/show/v/presentationEvent/state`, 'occurring');
    send(`${doc}/show/v/presentationEvent/occurrences`, 3);
    assert.equal(messages.length, 0);
    send(`${doc}/show/v/currentTime/attributionEvent/value`, 12.5);
    assert.equal(messages.at(-1).target.state, 'OCCURRING');
    assert.equal(messages.at(-1).target.media.path, 'v');
    assert.equal(messages.at(-1).target.playhead, 12.5);
    assert.equal(messages.at(-1).target.occurrence, 3);
});


test('a historical retained currentTime does not seek a late subscriber, while a live seek presents it', () => {
    const { send, messages } = mediaWire();
    send(`${doc}/show/v/presentationEvent/state`, 'occurring', true);
    assert.equal(messages.length, 1);
    assert.equal(messages[0].target.catchUp, true);
    assert.equal(messages[0].target.playhead, undefined);
    send(`${doc}/show/v/currentTime/attributionEvent/value`, 4, true);
    assert.equal(messages.length, 1);
    send(`${doc}/show/v/currentTime/attributionEvent/value`, 12.5);
    assert.equal(messages.at(-1).target.playhead, 12.5);
    assert.equal(messages.at(-1).target.state, 'OCCURRING');
});

test('retained occurring and paused states emit catchUp targets for local media only, even before nodes arrive', () => {
    const { send, messages } = wireOnMessages();
    send(`${doc}/show/bg/presentationEvent/state`, 'occurring', true);
    send(`${doc}/show/p/presentationEvent/state`, 'paused', true);
    send(`${doc}/show/s/presentationEvent/state`, 'sleeping', true);
    send(`${doc}/show/remote/presentationEvent/state`, 'occurring', true);
    send(`${doc}/show/presentationEvent/state`, 'occurring', true);
    send(`${doc}/nodes`, [
        { id: 'show', type: 'body' },
        { id: 'bg', type: 'media', mime: 'image/svg+xml', src: 'bg.svg' },
        { id: 'p', type: 'media', mime: 'image/png', src: 'p.png' },
        { id: 's', type: 'media', mime: 'image/png', src: 's.png' },
        { id: 'remote', type: 'media', mime: 'image/png', src: 'r.png', device: 'second#0' },
    ], true);
    assert.deepEqual(messages.map((m) => [m.path, m.target.state, m.target.catchUp, m.target.restart, m.target.occurrence]), [
        ['bg', 'OCCURRING', true, undefined, undefined],
        ['p', 'PAUSED', true, undefined, undefined],
    ]);
    const before = messages.length;
    send(`${doc}/show/s/presentationEvent/state`, 'occurring', false);
    assert.equal(messages.length, before);
});

test('actions on a node placed on a remote device do not reach the Scene', () => {
    const { send, messages } = wireOnMessages();
    send(`${doc}/nodes`, [
        { id: 'show', type: 'body' },
        { id: 'remote', type: 'media', mime: 'image/png', src: 'r.png', device: 'vr(1)', deviceId: 'd1' },
    ]);
    send(`${doc}/show/remote/preparationEvent/actionNotification`, { action: 'start' });
    send(`${doc}/show/remote/presentationEvent/actionNotification`, { action: 'start' });
    assert.deepEqual(messages.filter((m) => m.kind === 'target'), []);
});

test('a cleared occurrence on document restart replaces the previous run count with zero', () => {
    const { send, messages } = mediaWire();
    send(`${doc}/show/v/presentationEvent/occurrences`, 7);
    send(`${doc}/show/v/presentationEvent/occurrences`);
    send(`${doc}/show/v/presentationEvent/actionNotification`, { action: 'start' });
    assert.equal(messages.at(-1).target.occurrence, 0);
});

test('an interface named canvas remains addressable beside canvas traffic', () => {
    const { send, messages } = mediaWire();
    send(`${doc}/show/v/canvas/attributionEvent/value`, 'label');
    assert.deepEqual(messages.at(-1).target, { properties: { canvas: 'label' } });
    send(`${doc}/show/v/canvas/presentationEvent/actionNotification`, { action: 'start' });
    assert.equal(messages.at(-1).target.media.anchor, 'canvas');
});
