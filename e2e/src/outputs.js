import { execFileSync } from 'node:child_process';
import { mkdir, mkdtemp, readFile, rename, rm, writeFile } from 'node:fs/promises';
import { hostname } from 'node:os';
import { join } from 'node:path';
import { WORK_COUNTS } from './timeline.js';

const TIMING_FIELDS = ['count', 'mean', 'min', 'median', 'p95', 'max'];
const BASELINE_FILES = ['results.jsonl', 'timings.jsonl'];
const timingKey = ({ scenario, path, segment }) => [scenario, path, segment].join(' ');

export function revision(repo) {
    const env = Object.fromEntries(Object.entries(process.env).filter(([name]) => !name.startsWith('GIT_')));
    const git = (...args) => execFileSync('git', ['-C', repo, ...args], { encoding: 'utf8', env }).trim();
    return { commit: git('rev-parse', 'HEAD'), dirty: Boolean(git('status', '--porcelain')), host: hostname() };
}

export async function writeOutputs(dir, runs, segments, revision) {
    const results = runs.map(({ scenario, result, startedAt, endedAt }) => ({
        scenario, ...revision, result: result.ok ? 'pass' : 'fail',
        step: result.step === undefined ? null : result.step + 1,
        reason: result.reason ?? null, duration: endedAt - startedAt,
    }));
    const timings = summarize(segments).map((row) => ({ ...row, ...revision }));
    await mkdir(dir, { recursive: true });
    await Promise.all([
        writeJSONL(dir, 'results.jsonl', results),
        writeJSONL(dir, 'segments.jsonl', segments),
        writeJSONL(dir, 'timings.jsonl', timings),
    ]);
    return { results, timings };
}

export async function saveBaseline(dir, { results, timings }, { keepOthers = false } = {}) {
    await mkdir(dir, { recursive: true });
    const pending = await mkdtemp(join(dir, '.pending-'));
    try {
        const ran = new Set(results.map(({ scenario }) => scenario));
        for (const [file, rows] of [[BASELINE_FILES[0], results], [BASELINE_FILES[1], timings]]) {
            const kept = keepOthers ? (await readJSONL(dir, file).catch((err) => { if (err.code === 'ENOENT') return []; throw err; }))
                .filter(({ scenario }) => !ran.has(scenario)) : [];
            await writeJSONL(pending, file, [...kept, ...rows].sort((a, b) => timingKey(a).localeCompare(timingKey(b))));
        }
        for (const file of BASELINE_FILES) await rename(join(pending, file), join(dir, file));
    } finally {
        await rm(pending, { recursive: true, force: true });
    }
}

export async function compareBaseline(dir, { results, timings }, host) {
    let baseline;
    try {
        baseline = await Promise.all(BASELINE_FILES.map((name) => readJSONL(dir, name)));
    } catch (err) {
        return err.code === 'ENOENT' ? 'Baseline comparison: no saved Baseline.' : `WARNING: could not read Baseline: ${err.message}`;
    }
    const [oldResults, oldTimings] = baseline;
    const ran = new Set(results.map(({ scenario }) => scenario));
    const oldScenarios = new Set(oldResults.map(({ scenario }) => scenario));
    const previous = new Map(oldResults.map((row) => [row.scenario, row]));
    const resultsChanged = [];
    for (const row of results) {
        const before = previous.get(row.scenario);
        if (!before) resultsChanged.push(`- ${row.scenario}: added (${row.result})`);
        else if (['result', 'step', 'reason'].some((field) => before[field] !== row[field])) {
            resultsChanged.push(`- ${row.scenario}: ${describeResult(before)} → ${describeResult(row)}`);
        }
    }
    const previousTimings = new Map(oldTimings.filter((row) => ran.has(row.scenario)).map((row) => [timingKey(row), row]));
    const currentTimings = new Map(timings.filter((row) => oldScenarios.has(row.scenario)).map((row) => [timingKey(row), row]));
    const hosts = [...new Set([...oldResults, ...oldTimings].map((row) => row.host))].sort();
    const otherHost = hosts.some((savedHost) => savedHost !== host);
    const timingChanges = [];
    const workChanges = [];
    for (const key of [...new Set([...previousTimings.keys(), ...currentTimings.keys()])].sort()) {
        const before = previousTimings.get(key);
        const after = currentTimings.get(key);
        if (!otherHost) describeChanges(timingChanges, key, before, after, TIMING_FIELDS);
        if ((before ?? after).segment === 'total') describeChanges(workChanges, key, before, after, WORK_COUNTS);
    }
    return [
        'Baseline comparison',
        'Results:', ...(resultsChanged.length ? resultsChanged.sort() : ['- unchanged']),
        'Timings (ms):', ...(otherHost ? [`- WARNING: Baseline host (${hosts.join(', ')}) differs from this host (${host}); timings were skipped.`] : timingChanges.length ? timingChanges : ['- unchanged']),
        'Work counts:', ...(workChanges.length ? workChanges : ['- unchanged']),
    ].join('\n');
}

function describeResult({ result, step, reason }) {
    const detail = [step && `step ${step}`, reason].filter(Boolean).join(', ');
    return detail ? `${result} (${detail})` : result;
}

function describeChanges(lines, key, before, after, fields) {
    for (const field of fields) {
        if (before?.[field] === after?.[field]) continue;
        lines.push(`- ${key} ${field}: ${before?.[field] ?? 'missing'} → ${after?.[field] ?? 'missing'}`);
    }
}

function summarize(segments) {
    const groups = new Map();
    for (const row of segments) {
        const key = timingKey(row);
        if (!groups.has(key)) groups.set(key, []);
        groups.get(key).push(row);
    }
    return [...groups.keys()].sort().map((key) => {
        const samples = groups.get(key);
        const [{ scenario, path, segment }] = samples;
        const values = samples.map(({ ms }) => ms).sort((a, b) => a - b);
        const count = values.length;
        const middle = Math.floor(count / 2);
        const row = {
            scenario, path, segment, count,
            mean: values.reduce((sum, ms) => sum + ms, 0) / count,
            min: values[0],
            median: count % 2 ? values[middle] : (values[middle - 1] + values[middle]) / 2,
            p95: values[Math.ceil(count * 0.95) - 1],
            max: values.at(-1),
        };
        if (segment === 'total') {
            for (const field of WORK_COUNTS) {
                if (samples.every((sample) => Number.isInteger(sample[field]))) {
                    row[field] = samples.reduce((sum, sample) => sum + sample[field], 0);
                }
            }
        }
        return row;
    });
}

async function readJSONL(dir, name) {
    const contents = await readFile(join(dir, name), 'utf8');
    return contents.split('\n').filter((line) => line.trim()).map((line) => {
        const row = JSON.parse(line);
        if (typeof row?.scenario !== 'string' || typeof row?.host !== 'string') throw new Error(`invalid Baseline row in ${name}`);
        return row;
    });
}

function writeJSONL(dir, name, rows) {
    return writeFile(join(dir, name), rows.map((row) => JSON.stringify(row) + '\n').join(''));
}
