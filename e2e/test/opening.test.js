import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRun } from '../src/run.js';
import { opening } from '../src/opening.js';
import { fakeClock } from './fake-clock.js';

const wire = (name) => JSON.parse(readFileSync(new URL(`../../engine/wire/testdata/${name}.json`, import.meta.url), 'utf8'));

test('opening waits for each started media and the declared canvas to draw', async () => {
    const svc = 'aop/tv';
    const metric = wire('reaction-metric');
    const bundle = metric.app;
    const doc = `${svc}/${bundle}/doc`;
    const run = createRun({ clock: fakeClock(), sink: {}, vars: { svc, doc } });
    const record = (topic, payload) => run.record({ topic, payload: JSON.stringify(payload) });
    const reaction = (ref, messages) => record(svc + '/metrics', { ...metric, ref, messages });
    const draw = (path) => run.observe({ kind: 'stage', change: 'draw', path, at: 3 });
    const assertStillOpening = async () => {
        await Promise.resolve();
        assert.equal(run.timeline.some(({ kind }) => kind === 'settled'), false);
    };

    const waiting = run.settle({ from: 0, bundle, player: 'screen', openingCanvases: ['menu'] });
    const path = 'menu/video1';
    const presentation = `${doc}/show/${path}/presentationEvent`;
    const start = { action: 'start', from: 4.2 };
    record(`${doc}/nodes`, wire('reaction').published[0].payload);
    record(presentation + '/actionNotification', start);
    reaction(svc + '/display/screen', 2);
    draw(path);
    await assertStillOpening();

    record(presentation + '/displayNotification', wire('display-began'));
    reaction(path, 0);
    await assertStillOpening();

    draw('menu');
    assert.deepEqual(await waiting, { ok: true });
});

test('the draw gate still waits when the display report reaches the tap first', async () => {
    const svc = 'aop/tv';
    const metric = wire('reaction-metric');
    const bundle = metric.app;
    const doc = `${svc}/${bundle}/doc`;
    const run = createRun({ clock: fakeClock(), sink: {}, vars: { svc, doc } });
    const record = (topic, payload) => run.record({ topic, payload: JSON.stringify(payload) });
    const reaction = (ref, messages) => record(svc + '/metrics', { ...metric, ref, messages });
    const path = 'menu/video1';
    const presentation = `${doc}/show/${path}/presentationEvent`;
    const start = { action: 'start', from: 4.2 };

    const waiting = run.settle({ from: 0, bundle, player: 'screen' });
    record(`${doc}/nodes`, wire('reaction').published[0].payload);
    record(presentation + '/actionNotification', start);
    reaction(svc + '/display/screen', 2);
    record(presentation + '/displayNotification', wire('display-began'));
    reaction(path, 0);
    await Promise.resolve();
    assert.equal(run.timeline.some(({ kind }) => kind === 'settled'), false);

    run.observe({ kind: 'stage', change: 'draw', path, at: 3 });
    assert.deepEqual(await waiting, { ok: true });
});

test('opening maps nested canvas topics through retained nodes and waits for their draw', () => {
    const example = wire('reaction');
    const svc = `aop/${example.service}`;
    const doc = `${svc}/${example.app}/doc`;
    const state = opening({ svc, doc, bundle: example.app, player: 'screen' });
    const record = (topic, payload, retained = false) => state.record({ kind: 'broker', topic, payload: JSON.stringify(payload), retained });
    record(`${doc}/nodes`, example.published[0].payload, true);
    record(`${doc}/show/menu/video1/canvas`, { ops: [] });
    state.record({ kind: 'metric', metric: 'reaction', app: example.app, ref: `${svc}/display/screen` });
    assert.deepEqual(state.waitingFor(), ['menu/video1 to draw its canvas']);
    state.record({ kind: 'stage', change: 'draw', path: 'menu/video1' });
    assert.deepEqual(state.waitingFor(), []);
});
