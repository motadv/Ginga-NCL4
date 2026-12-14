import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { compareBaseline, saveBaseline, writeOutputs } from '../src/outputs.js';

test('a saved Baseline reports exact work changes separately from timings on either host', async (t) => {
    const dir = await mkdtemp(join(tmpdir(), 'ncl-outputs-'));
    t.after(() => rm(dir, { recursive: true, force: true }));
    const baseline = join(dir, 'baseline');
    const latest = join(dir, 'latest');
    const scenario = 'focus/03';
    const revision = { commit: 'abc', dirty: false, host: 'first' };
    const runs = [{ scenario, result: { ok: true }, startedAt: 100, endedAt: 150 }];
    const sample = (step, ms, messages) => ({
        scenario, path: 'key', input: 'ENTER', step, segment: 'total', from: 100, to: 100 + ms, ms,
        messages, linksChecked: 3, linksFired: 1, transitions: 2, followUps: 1,
    });

    const original = await writeOutputs(latest, runs, [sample(1, 3, 2), sample(2, 7, 3), sample(3, 8, 4)], revision);
    assert.deepEqual(original.results[0], {
        scenario, ...revision, result: 'pass', step: null, reason: null, duration: 50,
    });
    assert.deepEqual(original.timings[0], {
        scenario, path: 'key', segment: 'total', count: 3, mean: 6, min: 3, median: 7, p95: 8, max: 8,
        messages: 9, linksChecked: 9, linksFired: 3, transitions: 6, followUps: 3, ...revision,
    });
    assert.match(await compareBaseline(baseline, original, 'first'), /no saved Baseline/);
    await saveBaseline(baseline, original);
    const savedTimings = await readFile(join(baseline, 'timings.jsonl'), 'utf8');

    const newer = await writeOutputs(latest, runs, [sample(1, 4, 4), sample(2, 7, 3), sample(3, 8, 4)], revision);
    const sameHost = await compareBaseline(baseline, newer, 'first');
    assert.match(sameHost, /Timings \(ms\):\n[\s\S]+min: 3 → 4\nWork counts:\n- focus\/03 key total messages: 9 → 11$/);
    const otherHost = await compareBaseline(baseline, newer, 'second');
    assert.match(otherHost, /Timings \(ms\):\n- WARNING: Baseline host \(first\) differs from this host \(second\); timings were skipped\.\nWork counts:\n- focus\/03 key total messages: 9 → 11$/);
    assert.equal(await readFile(join(baseline, 'timings.jsonl'), 'utf8'), savedTimings);
});

test('saving a selection replaces only the selected Scenarios in the Baseline', async (t) => {
    const dir = await mkdtemp(join(tmpdir(), 'ncl-outputs-'));
    t.after(() => rm(dir, { recursive: true, force: true }));
    const baseline = join(dir, 'baseline');
    const latest = join(dir, 'latest');
    const revision = { commit: 'abc', dirty: false, host: 'first' };
    const run = (scenario, ok) => ({ scenario, result: ok ? { ok } : { ok, step: 0, reason: 'broke' }, startedAt: 0, endedAt: 10 });
    const sample = (scenario) => ({ scenario, path: 'key', step: 1, segment: 'total', from: 0, to: 5, ms: 5 });

    await saveBaseline(baseline, await writeOutputs(latest, [run('a/01', true), run('b/01', true)], [sample('a/01'), sample('b/01')], revision));
    await saveBaseline(baseline, await writeOutputs(latest, [run('b/01', false)], [sample('b/01')], { ...revision, commit: 'def' }), { keepOthers: true });

    const rows = async (file) => (await readFile(join(baseline, file), 'utf8')).trim().split('\n').map((line) => JSON.parse(line));
    assert.deepEqual((await rows('results.jsonl')).map(({ scenario, result, commit }) => [scenario, result, commit]), [['a/01', 'pass', 'abc'], ['b/01', 'fail', 'def']]);
    assert.deepEqual((await rows('timings.jsonl')).map(({ scenario, commit }) => [scenario, commit]), [['a/01', 'abc'], ['b/01', 'def']]);
});

test('saving a full run replaces the Baseline, dropping Scenarios that no longer run', async (t) => {
    const dir = await mkdtemp(join(tmpdir(), 'ncl-outputs-'));
    t.after(() => rm(dir, { recursive: true, force: true }));
    const baseline = join(dir, 'baseline');
    const latest = join(dir, 'latest');
    const revision = { commit: 'abc', dirty: false, host: 'first' };
    const run = (scenario) => ({ scenario, result: { ok: true }, startedAt: 0, endedAt: 10 });

    await saveBaseline(baseline, await writeOutputs(latest, [run('a/01'), run('b/01')], [], revision));
    await saveBaseline(baseline, await writeOutputs(latest, [run('a/01')], [], revision));

    const saved = (await readFile(join(baseline, 'results.jsonl'), 'utf8')).trim().split('\n').map((line) => JSON.parse(line).scenario);
    assert.deepEqual(saved, ['a/01']);
});
