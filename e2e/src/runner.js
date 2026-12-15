import { checkStage } from './assertion.js';
import { matches, observed } from './match.js';

export const STEP_TYPES = ['key', 'recognize', 'edit', 'expect', 'never', 'pixels', 'capture'];
const CHECK_TYPES = new Set(['expect', 'never', 'pixels']);
export const DEFAULT_TIMEOUT_MS = 5000;
const STAGE_TIMEOUT_MS = 2000;

export const stepType = (step) => STEP_TYPES.find((type) => Object.hasOwn(step, type));
export const isCheck = (type) => CHECK_TYPES.has(type);
export const isPlayerError = (entry) => entry.kind === 'console' && entry.level === 'error';

export function* scenarioSteps(steps, previous, { continueOnFailure = false } = {}) {
    for (const [stepIndex, step] of steps.entries()) {
        const type = stepType(step);
        const outcome = yield { stepIndex, type, step, previous };
        previous = outcome;
        if (outcome.failure && !(continueOnFailure && isCheck(type))) {
            return { ok: false, step: stepIndex, reason: `step ${stepIndex + 1}${type ? ` (${type})` : ''}: ${outcome.failure}` };
        }
    }
    return { ok: true };
}

export function checkWindow(step, previous) {
    const stage = step.pixels || (step.expect ?? step.never)?.stage;
    const [lo, hi] = step.within ?? [0, stage ? STAGE_TIMEOUT_MS : DEFAULT_TIMEOUT_MS];
    return [previous.at + lo, previous.at + hi];
}

export function checkOutcome(step, previous, entries, through) {
    const [start, end] = checkWindow(step, previous);
    const pattern = step.expect ?? step.never;
    if (!step.pixels && !pattern?.stage) return checkState(step, previous, entries, through);
    const candidates = entries.map((entry, entryIndex) => ({ entry, entryIndex })).filter(({ entry, entryIndex }) =>
        entry.at >= start && entry.at <= end && entry.at <= through && (entry.at !== previous.at || entryIndex > previous.entryIndex))
        .sort((a, b) => a.entry.at - b.entry.at);

    let last;
    for (const { entry, entryIndex } of candidates) {
        const verdict = matchStage(entry, step, pattern);
        if (!verdict) continue;
        last = { ...verdict, at: entry.at, entryIndex };
        if (verdict.failure) continue;
        return { ...last, ...(step.never && { failure: `an excluded pattern matched on the stage` }) };
    }
    if (through < end) return undefined;
    if (step.never) return { at: end, entryIndex: -1, observed: { window: 'clean' } };
    const failure = `no match within [${start - previous.at}, ${end - previous.at}] ms`;
    return { ...last, at: end, entryIndex: last?.entryIndex ?? -1, failure: last?.failure ? `${failure}: ${last.failure}` : failure };
}

function matchStage(entry, step, pattern) {
    if (entry.kind !== 'stage-sample' && entry.kind !== 'stage') return undefined;
    if (!step.pixels) return entry.media && checkStage(pattern.stage, entry.media);
    if (!entry.pixels) return undefined;
    const failure = Object.entries(step.pixels).find(([point, color]) => entry.pixels[point] !== color.toLowerCase());
    const color = failure && entry.pixels[failure[0]];
    return { observed: entry.pixels, failure: failure && `pixel ${failure[0]} was ${color ?? 'outside the stage'}, expected ${failure[1]}` };
}

function checkState(step, previous, entries, through) {
    const [start, end] = checkWindow(step, previous);
    const pattern = step.expect ?? step.never;
    const states = entries.map((entry, entryIndex) => ({ entry, entryIndex }))
        .filter(({ entry }) => entry.kind === 'state').sort((a, b) => a.entry.at - b.entry.at);
    const reaction = previous.refs && inputReaction(previous, states, end);
    if (previous.refs && !reaction) {
        if (through < end) return undefined;
        return { at: end, entryIndex: -1, failure: `the Reaction to ${previous.refs[0]} never arrived within [${start - previous.at}, ${end - previous.at}] ms` };
    }
    // A check after an input opens on the state its Reaction left, never on the state the input was about to change.
    const opening = reaction && reaction.entry.at >= (start === previous.at ? Math.floor(start) : start) ? reaction : undefined;
    if (reaction) through = Math.max(through, opening ? Math.max(start, opening.entry.at) : reaction.entry.at);
    const received = states.filter(({ entry }) => entry.at <= through);
    const beforeWindow = ({ entry, entryIndex }) => entry.at < start ||
        (entry.at === start && start === previous.at && entryIndex <= previous.entryIndex);
    const initial = opening ?? received.findLast(beforeWindow);
    const candidates = [
        ...(initial && start <= through ? [{ ...initial, at: opening ? opening.entry.at : Math.max(start, initial.entry.at) }] : []),
        ...received.slice(opening ? received.indexOf(opening) + 1 : 0)
            .filter((candidate) => candidate.entry.at <= end && (opening || !beforeWindow(candidate))).map((candidate) => ({ ...candidate, at: candidate.entry.at })),
    ];
    for (const { entry, entryIndex, at } of candidates) {
        if (!matches(pattern, absentAsNull(pattern, entry.state))) continue;
        const result = { at, entryIndex, observed: observed(pattern, absentAsNull(pattern, entry.state)) };
        return step.never ? { ...result, failure: `an excluded state pattern matched ${JSON.stringify(pattern)}` } : result;
    }
    if (through < end) return undefined;
    if (step.never) return { at: end, entryIndex: -1, observed: { window: 'clean' } };
    return { at: end, entryIndex: -1, failure: `no state match for ${JSON.stringify(pattern)} within [${start - previous.at}, ${end - previous.at}] ms` };
}

// Metric stamps are whole milliseconds, so the input's own millisecond counts as after it.
const inputReaction = (input, states, end) => states.find(({ entry }) =>
    input.refs.includes(entry.ref) && entry.at >= Math.floor(input.at) && entry.at <= end);

function absentAsNull(pattern, value) {
    if (pattern === null) return value === undefined ? null : value;
    if (typeof pattern !== 'object' || value === null || typeof value !== 'object') return value;
    return Object.assign(Array.isArray(value) ? [] : {}, value,
        Object.fromEntries(Object.entries(pattern).map(([key, child]) => [key, absentAsNull(child, value[key])])));
}
