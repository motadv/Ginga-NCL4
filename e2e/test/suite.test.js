import test from 'node:test';
import assert from 'node:assert/strict';
import { runSuite } from '../src/suite.js';

const scenario = (n) => ({ id: `focus/0${n}`, name: `0${n}-s`, bundle: 'focus', title: `Scenario ${n}`, tests: 'A.3.13 p.140', steps: [{ key: 'ENTER', see: 'the stage changes' }] });

test('every Scenario runs in order and a clean suite exits 0', async () => {
    const ran = [];
    const runScenario = async (s) => {
        ran.push(s.id);
        return { scenario: s.id, name: s.name, result: { ok: true } };
    };
    const { runs, code } = await runSuite({ scenarios: [scenario(1), scenario(2)], runScenario });
    assert.deepEqual([ran, runs.map((run) => run.scenario), code], [['focus/01', 'focus/02'], ['focus/01', 'focus/02'], 0]);
});

test('a harness failure fails the run and the rest still play', async () => {
    const ran = [];
    const runScenario = async (s) => {
        ran.push(s.id);
        return { scenario: s.id, name: s.name, result: s.id === 'focus/01' ? { ok: false, reason: 'step 1: timeout' } : { ok: true } };
    };
    const { runs, code } = await runSuite({ scenarios: [scenario(1), scenario(2)], runScenario });
    assert.deepEqual([ran, runs.length, code], [['focus/01', 'focus/02'], 2, 1]);
});

test('concurrent workers preserve Scenario order in runs and assign distinct worker indices', async () => {
    const workers = new Set();
    let inFlight = 0;
    let maxInFlight = 0;
    const runScenario = async (s, workerIndex) => {
        workers.add(workerIndex);
        maxInFlight = Math.max(maxInFlight, ++inFlight);
        await new Promise((resolve) => setTimeout(resolve, s.id === 'focus/01' ? 20 : 5));
        inFlight--;
        return { scenario: s.id, name: s.name, result: { ok: true } };
    };
    const { runs, code } = await runSuite({ scenarios: [scenario(1), scenario(2), scenario(3)], runScenario, concurrency: 2 });
    assert.deepEqual(runs.map((run) => run.scenario), ['focus/01', 'focus/02', 'focus/03']);
    assert.equal(code, 0);
    assert.equal(maxInFlight, 2);
    assert.deepEqual([...workers].sort(), [0, 1]);
});
