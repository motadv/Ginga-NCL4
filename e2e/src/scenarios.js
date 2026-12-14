import { readdir, readFile } from 'node:fs/promises';
import { join } from 'node:path';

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
