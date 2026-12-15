import { readdir, readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { DEFAULT_TIMEOUT_MS } from './runner.js';

export async function loadScenarios(dir) {
    const scenarios = [];
    for (const bundle of (await readdir(dir)).sort()) {
        for (const file of (await readdir(join(dir, bundle))).filter((f) => /^\d+-.+\.json$/.test(f)).sort()) {
            let scenario;
            try {
                scenario = JSON.parse(await readFile(join(dir, bundle, file), 'utf8'));
            } catch (err) {
                throw new Error(`scenarios/${bundle}/${file}: ${err.message}`);
            }
            scenarios.push({ ...scenario, id: `${bundle}/${file.split('-')[0]}`, name: file.replace(/\.json$/, ''), bundle });
        }
    }
    return scenarios;
}

export const isTvScenario = (s) => s.bundle.startsWith('tv-');

// Unwatched runs skip the long real-time TV use-case Scenarios by default unless asked for via -s or --all.
export function defaultRunScenarios(scenarios) {
    return scenarios.filter((s) => !isTvScenario(s));
}

export function selectScenarios(scenarios, values) {
    if (!values) return scenarios;
    const selectors = values.map((value) => ({ value, matches: nameMatcher(value) }));
    const unknown = selectors
        .filter(({ matches }) => !scenarios.some((s) => namesOf(s).some((name) => matches(name))))
        .map(({ value }) => value);
    if (unknown.length) {
        throw new Error(`-s: no Scenario matches ${unknown.map((v) => `'${v}'`).join(', ')} (give an id such as focus/03, a <bundle>/<name>, a bundle or a pattern such as 'tv-*')`);
    }
    return scenarios.filter((s) => selectors.some(({ matches }) => namesOf(s).some((name) => matches(name))));
}

const namesOf = (s) => [s.id, `${s.bundle}/${s.name}`, `${s.bundle}/${s.name.replace(/^\d+-/, '')}`, s.bundle];

// A selector with * or ? is a glob over the same names an exact selector matches.
function nameMatcher(selector) {
    if (!/[*?]/.test(selector)) return (name) => name === selector;
    const pattern = selector.replace(/[.+^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*').replace(/\?/g, '.');
    const glob = new RegExp(`^${pattern}$`);
    return (name) => glob.test(name);
}

export function skipDisabled(scenarios, values) {
    const named = (s) => [s.id, `${s.bundle}/${s.name}`, `${s.bundle}/${s.name.replace(/^\d+-/, '')}`].some((name) => values?.includes(name));
    const skipped = scenarios.filter((s) => s.disabled !== undefined && !named(s));
    return { scenarios: scenarios.filter((s) => !skipped.includes(s)), skipped };
}

export const disabledLine = (s) => `- ${s.id} ${s.name}: disabled, ${s.disabled}`;

// Deterministic longest-processing-time bin packing so heavy tv-* Scenarios do not pile into one CI shard.
export function shardScenarios(scenarios, index, total) {
    if (total <= 1) return scenarios;
    const loads = Array(total).fill(0);
    const bins = Array.from({ length: total }, () => []);
    const ranked = scenarios
        .map((scenario, order) => ({ scenario, order, weight: estimateWeight(scenario) }))
        .sort((a, b) => (b.weight - a.weight) || (a.order - b.order));
    for (const item of ranked) {
        let lightest = 0;
        for (let b = 1; b < total; b++) if (loads[b] < loads[lightest]) lightest = b;
        bins[lightest].push(item);
        loads[lightest] += item.weight;
    }
    return bins[index - 1].sort((a, b) => a.order - b.order).map(({ scenario }) => scenario);
}

function estimateWeight(scenario) {
    let weight = 1000;
    for (const step of scenario.steps ?? []) {
        if (step.never) weight += (step.within?.[1] ?? DEFAULT_TIMEOUT_MS) + 500;
        else if (step.expect && step.within) weight += step.within[0] > 0 ? step.within[0] : (step.within[1] > DEFAULT_TIMEOUT_MS ? step.within[1] * 0.7 : 50);
        else if (step.pixels || step.capture) weight += 100;
        else weight += 30;
    }
    return weight;
}
