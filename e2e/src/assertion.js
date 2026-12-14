import { mismatch, observed } from './match.js';

export const OTHERS = '*';

export function checkStage(assertion, media) {
    const results = Object.entries(assertion).map(([key, pattern]) =>
        key === OTHERS ? checkOthers(pattern, media.filter((m) => !Object.hasOwn(assertion, m.path))) : checkPath(key, pattern, media.filter((m) => m.path === key)));
    return {
        outcome: results.every((r) => !r.failure) ? 'pass' : 'fail',
        observed: Object.fromEntries(Object.keys(assertion).map((key, i) => [key, results[i].observed])),
        failure: results.find((r) => r.failure)?.failure,
    };
}

function checkPath(path, pattern, found) {
    if (found.length > 1) return { observed: `duplicate, ${found.length} on the stage`, failure: `${found.length} contents on the stage have the path '${path}'` };
    const [entry] = found;
    if (pattern === null) return entry ? { observed: 'present', failure: `${path} is on the stage` } : { observed: 'absent' };
    if (!entry) return { observed: 'absent', failure: `${path} is not on the stage` };
    if (!Object.keys(pattern).length) return { observed: 'present' };
    const miss = mismatch(pattern, entry);
    return { observed: observed(pattern, entry), failure: miss && `${path}'s ${miss.field} is ${shown(miss.value)}` };
}

function checkOthers(pattern, others) {
    const results = others.map((entry) => [entry.path, checkPath(entry.path, pattern, [entry])]);
    const failed = results.find(([, r]) => r.failure);
    return {
        observed: Object.fromEntries(results.map(([path, r]) => [path, r.observed])),
        failure: failed && `${failed[1].failure} (under "${OTHERS}")`,
    };
}

const shown = (value) => (value === undefined ? 'missing' : JSON.stringify(value));
