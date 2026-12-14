import test from 'node:test';
import assert from 'node:assert/strict';
import { buildSummary } from '../src/summary.js';

const scenarioRun = (scenario, name, result) => ({ scenario, name, bundle: 'focus', result });

test('the summary counts the passes, gives each failure with its step and reason', () => {
    const runs = [
        scenarioRun('focus/01', '01-move-right', { ok: true }),
        scenarioRun('focus/02', '02-move-down', { ok: false, step: 3, reason: 'step 4 (wait): no message on a/doc/focus within 5000 ms' }),
    ];
    assert.equal(buildSummary({ runs, outputDir: 'runs/latest' }), `1 of 2 Scenarios passed.
Failed:
- focus/02 02-move-down: step 4 (wait): no message on a/doc/focus within 5000 ms
Run outputs: runs/latest`);
});

test('the summary warns of each disabled Scenario it skipped, without counting it', () => {
    const runs = [scenarioRun('set/01', '01-move', { ok: true })];
    const skipped = [{ id: 'set/05', name: '05-animates', disabled: 'assigns at once (#307)' }];
    assert.equal(buildSummary({ runs, skipped }), `1 of 1 Scenarios passed.
WARNING: disabled, so skipped:
- set/05 05-animates: disabled, assigns at once (#307)`);
});
