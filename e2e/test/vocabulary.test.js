import test from 'node:test';
import assert from 'node:assert/strict';
import { checkScenarios } from '../src/check.js';
import { checkOutcome } from '../src/runner.js';

test('a check chooses the first matching stamp inside its inclusive window', () => {
    const entries = [16, 13, 12].map((at) => ({ kind: 'state', at, state: { 'body/blue/focus': 'focused' } }));
    const check = { expect: { 'body/blue/focus': 'focused' }, within: [2, 6] };
    const result = checkOutcome(check, { at: 10, entryIndex: -1 }, entries, 17);
    assert.equal(result.at, 12);
    assert.equal(result.entryIndex, 2);
});

test('state already true cannot match before the lower-bound time or the input\'s Reaction has been observed', () => {
    const check = { expect: { 'body/blue/focus': 'focused' }, within: [100, 200] };
    const entries = [{ kind: 'state', at: 10, state: { 'body/blue/focus': 'focused' } }];
    assert.equal(checkOutcome(check, { at: 10, entryIndex: 0 }, entries, 50), undefined);
    assert.equal(checkOutcome(check, { at: 10, entryIndex: 0 }, entries, 110).at, 110);
    const afterKey = { expect: { 'body/blue/focus': 'focused' } };
    assert.equal(checkOutcome(afterKey, { at: 10, entryIndex: 0, refs: ['ENTER'] }, entries, 110), undefined);
    const reaction = { kind: 'state', at: 12, ref: 'ENTER', state: { 'body/blue/focus': 'focused' } };
    assert.equal(checkOutcome(afterKey, { at: 10, entryIndex: 0, refs: ['ENTER'] }, [...entries, reaction], 10).at, 12);
});

test('the Scenario checker accepts the new vocabulary and rejects removed forms', () => {
    const steps = [
        { key: 'CURSOR_RIGHT', see: 'The white outline moves right.' },
        { recognize: { modality: 'handPose', key: 'THUMBS_UP' }, see: 'The green card appears.' },
        { edit: { id: 'e1', command: 'stopDocument' }, see: 'The stage goes black.' },
        { expect: { 'body/red/focus': 'focused' }, within: [0, 500], see: 'The outline surrounds IMAGE 1.' },
        { never: { stage: { red: {} } }, see: 'For 5 s, the top left stays black.' },
        { pixels: { '20,50': '#ff0080' }, see: 'The box top left is pink.' },
        { capture: true, see: 'The box top left is still pink.' },
    ];
    const scenario = { id: 'feature/01', bundle: 'feature', title: 'A test', tests: 'A behaviour (A.3.22.2 p.171)', steps };
    const paths = { feature: ['red'] };
    assert.deepEqual(checkScenarios([scenario], paths), []);

    const removed = [
        { repeat: 2, steps }, { probe: true }, { publish: '{doc}/edit', retain: true },
        { wait: '{doc}/focus', none: { topic: '{doc}/edit' } }, { forbid: '{doc}/focus' },
        { expect: { topic: '{svc}/display/{player}' } },
        { key: 'ENTER', via: 'wire', label: 'old', as: 'start' },
        { expect: { topic: '{doc}/focus' }, after: { step: 'start', ms: [0, 20] } },
    ];
    for (const step of removed) {
        assert.ok(checkScenarios([{ ...scenario, steps: [{ see: 'The stage stays black.', ...step }] }], paths).length, JSON.stringify(step));
    }
    assert.match(checkScenarios([{ ...scenario, steps: [{ capture: true }] }], paths).join(), /see is required/);
});
