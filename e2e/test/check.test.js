import test from 'node:test';
import assert from 'node:assert/strict';
import { checkScenarios } from '../src/check.js';

const paths = { focus: ['red', 'blue', 'menu/icon'] };
const scenario = (steps, fields = {}) => ({
    id: 'focus/01',
    bundle: 'focus',
    title: 'Focus moves to the blue image',
    tests: 'The cursor moves Focus (A.3.13 p.140).',
    steps: steps.map((step) => ({ see: 'The outline surrounds IMAGE 2.', ...step })),
    ...fields,
});

test('a Scenario checks state paths, stage paths and comparators', () => {
    const problems = checkScenarios([scenario([
        { expect: { 'body/red/left/attributionEvent/value': { '>': 3 } } },
        { expect: { stage: { 'menu/icno': {} } } },
        { expect: { topic: '{doc}/focus', payload: { path: 'red' } } },
    ])], paths);
    assert.match(problems[0], /bad comparator/);
    assert.match(problems[1], /'menu\/icno' is not in the bundle/);
    assert.match(problems[2], /invalid state key 'topic'/);
});

test('a checked node list makes a script-added node known to later state and stage checks', () => {
    assert.deepEqual(checkScenarios([scenario([
        { expect: { nodes: [{ id: 'body' }, { id: 'new' }] } },
        { expect: { 'body/new/presentationEvent/state': 'occurring' } },
        { expect: { stage: { new: {} } } },
    ])], paths, { focus: ['body', 'body/red'] }), []);
});

test('format errors name the malformed input, check and Scenario fields', () => {
    const problems = checkScenarios([scenario([
        { key: 'INFO', see: '' },
        { recognize: { modality: '#', key: '' } },
        { edit: { command: 'stopDocument' } },
        { pixels: { '-1,0': 'red' }, within: [-1, 100] },
        { never: { stage: { red: true } }, within: [100, 1] },
        { capture: false },
    ], { disabled: true, expectedErrors: [], watch: ['old'] })], paths).join('\n');
    for (const problem of [/watch/, /expectedErrors/, /disabled/, /key must be a Player key/, /see is required/, /recognize must/, /edit must/, /pixels must/, /within must/, /pattern for 'red'/, /capture must/]) {
        assert.match(problems, problem);
    }
});

test('state patterns validate wire paths from ncl-paths, preserving dotted property names', () => {
    const wirePaths = { focus: ['body', 'body/red', 'body/menu', 'body/menu/icon'] };
    assert.deepEqual(checkScenarios([scenario([
        { expect: { 'body/red/presentationEvent/state': 'occurring', 'body/menu/icon/application.currentFocus/attributionEvent/value': { '>=': 1 } } },
        { never: { editResults: { e1: { outcome: 'ignored' } }, 'body/menu/icon/focus': null } },
    ])], paths, wirePaths), []);
    const errors = checkScenarios([scenario([
        { expect: { 'body/missing/clip/presentationEvent/state': 'occurring' } },
        { expect: { 'body/red/presentationEvent/actionNotification': {} } },
        { expect: { 'body/red/presentationEvent/sttae': 'sleeping' } },
    ])], paths, wirePaths);
    assert.equal(errors.length, 3);
    assert.match(errors[0], /not in the bundle/);
    assert.match(errors[1], /state key/);
    assert.match(errors[2], /state key/);
});

test('state checks can name a node added by an earlier edit', () => {
    assert.deepEqual(checkScenarios([scenario([
        { edit: { id: 'e', command: 'addNode', parentId: 'menu', xmlNode: '<media id="extra" src="x.png"/>' } },
        { expect: { 'body/menu/extra/visible/attributionEvent/value': true } },
    ])], paths, { focus: ['body', 'body/menu'] }), []);
});

test('presentation state needs a known node or declared interface rather than a misspelled child', () => {
    const wirePaths = { focus: ['body', 'body/red'] };
    const interfaces = { focus: ['body/red/intro', 'body/entry'] };
    assert.deepEqual(checkScenarios([scenario([
        { expect: { 'body/red/intro/presentationEvent/state': 'occurring', 'body/entry/presentationEvent/state': 'occurring' } },
    ])], paths, wirePaths, interfaces), []);
    const errors = checkScenarios([scenario([
        { expect: { 'body/redd/presentationEvent/state': 'occurring' } },
        { expect: { 'body/red/intrro/presentationEvent/state': 'occurring' } },
    ])], paths, wirePaths, interfaces);
    assert.equal(errors.length, 2);
});
