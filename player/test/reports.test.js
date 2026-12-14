import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { createReporter, displayBeganReport, endReport, keyReport, preparationReport, shownReport } from '../src/transport/reports.js';
import { CONFIG } from '../src/config.js';
import { docPrefix } from '../src/transport/topics.js';

const example = (file) => JSON.parse(readFileSync(new URL(`../../engine/wire/testdata/${file}`, import.meta.url), 'utf8'));
const topics = example('report-topics.json');
const shownAt = 1767225600310;

test('a natural end reports its presentation stops, as the report example', () => {
    assert.deepEqual(endReport(), example('report.json'));
});

test('a display that began reports its start\'s occurrence and times, as the displayBegan example', () => {
    assert.deepEqual(displayBeganReport({ occurrence: 2, currentTime: 2.5, shownAt }, 1767225600312), example('display-began.json'));
});

const shownKinds = [['seeked', 12.5], ['resumed', 4.25], ['stalled', 6], ['playing', 6]];

for (const [kind, currentTime] of shownKinds) {
    test(`a ${kind} report carries the occurrence, the content shown and its times, as the ${kind} example`, () => {
        assert.deepEqual(shownReport(kind, { occurrence: 2, currentTime, shownAt }, 1767225600312), example(`${kind}.json`));
    });
}

test('an untimed display reports no currentTime', () => {
    assert.equal('currentTime' in displayBeganReport({ occurrence: 3, shownAt: 1 }, 2), false);
});

test('a key press reports its keyEvent starts, as the key press example', () => {
    assert.deepEqual(keyReport('CURSOR_DOWN', 'press'), example('key-press.json'));
});

test('a key release reports its keyEvent stops, as the key release example', () => {
    assert.deepEqual(keyReport('CURSOR_DOWN', 'release'), example('key-release.json'));
});

test('a loaded preparation reports its preparation stops, as the preparation example', () => {
    assert.deepEqual(preparationReport('stops'), example('preparation.json'));
});

test('a load the Player cannot make reports its preparation aborts, as the preparation aborts example', () => {
    assert.deepEqual(preparationReport('aborts'), example('preparation-aborts.json'));
});

test('a starting preparation reports its preparation starts', () => {
    assert.deepEqual(preparationReport('starts'), { transition: 'starts' });
});

function reporterOf(pathFor) {
    const published = [];
    const publish = (topic, payload) => published.push({ topic, payload });
    return { published, reporter: createReporter({ publish, pathFor, now: () => 1767225600312 }) };
}

function inApp(service, app, run) {
    const saved = { ...CONFIG };
    Object.assign(CONFIG, { service_id: service, app_id: app });
    try { run(); } finally { Object.assign(CONFIG, saved); }
}

test('the Player reports on the node\'s topics, one level per composition, as the report topics example', () => {
    const { published, reporter } = reporterOf();
    const node = topics.node;
    inApp(topics.service, topics.app, () => {
        reporter.end(node);
        reporter.preparation(node, 'stops');
        reporter.key('CURSOR_DOWN', 'press');
        reporter.key('CURSOR_DOWN', 'release');
        reporter.displayBegan(node, { occurrence: 2, currentTime: 2.5, shownAt });
        for (const [kind, currentTime] of shownKinds) reporter.shown(kind, node, { occurrence: 2, currentTime, shownAt });
    });
    assert.deepEqual(published, [
        { topic: topics.end, payload: example('report.json') },
        { topic: topics.preparation, payload: example('preparation.json') },
        { topic: topics.key, payload: example('key-press.json') },
        { topic: topics.key, payload: example('key-release.json') },
        { topic: topics.display, payload: example('display-began.json') },
        ...shownKinds.map(([kind]) => ({ topic: topics.display, payload: example(`${kind}.json`) })),
    ]);
});

test('the Player answers a canvas read on the per-node golden topic (ADR nclua)', () => {
    const golden = example('canvas-topics.json');
    const { published, reporter } = reporterOf((path) => path === golden.node ? golden.path : path);
    inApp(golden.service, golden.app, () => reporter.canvasAnswer(golden.node, '3', { values: [48, 23] }));
    assert.deepEqual(published, [{ topic: golden.answer, payload: example('canvas-answer.json') }]);
});
