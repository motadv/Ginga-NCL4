import { createStateAdapter, brokerObservation, recognitionMessage, editMessage } from './state.js';
import { opening, OPEN_TIMEOUT_MS } from './opening.js';
import { checkOutcome, checkWindow, isCheck, isPlayerError, scenarioSteps } from './runner.js';
import { describeRef } from './timeline.js';

const SAMPLE_INTERVAL_MS = 50;
// Baseline of 1 Dec 2026: Reactions arrived 3.7 ms after their stamp on average, 22.5 ms at worst, over 1,038.
export const DELIVERY_HORIZON_MS = 500;

export const abortError = () => Object.assign(new Error('aborted'), { name: 'AbortError' });
export const isAbortError = (err) => err?.name === 'AbortError';

export function createRun({
    clock, sink, vars = {}, pace = 0, expectedErrors = [], signal,
    onStep = () => {}, beforeInput, onInput = () => {}, onCheck = () => {},
    continueOnFailure = false, takeCaptures = true, pixelChecks = true,
}) {
    const timeline = [];
    const probes = [];
    const failures = [];
    let captureCount = 0;
    let playerError;
    let wake;
    let completeThrough = -Infinity;
    let lateReaction;
    let settledAt;
    const throwIfAborted = () => { if (signal?.aborted) throw abortError(); };

    function observe(entry) {
        timeline.push(entry);
        if (entry.kind === 'state' && entry.at < completeThrough) {
            lateReaction ??= `late Reaction to ${describeRef(entry.ref)}: stamped ${entry.at}, received ${entry.receivedAt}, ` +
                `${(entry.receivedAt - entry.at).toFixed(1)} ms after its stamp, past the ${DELIVERY_HORIZON_MS} ms delivery horizon`;
        }
        if (isPlayerError(entry) && !expectedErrors.some((source) => entry.location?.includes(source))) playerError ??= entry;
        wake?.();
    }

    const stateAdapter = createStateAdapter({ ...vars, emit: observe });

    function record(message) {
        observe(brokerObservation(message, vars));
        stateAdapter.record(message);
    }

    const playerFailure = () => `the Player's console logged an error: ${playerError.text}`;
    const harnessFailure = () => stateAdapter.failure ?? lateReaction;
    const note = (entry) => observe({ at: clock.now(), ...entry });
    const pause = (ms) => new Promise((resolve) => clock.setTimeout(resolve, ms));

    function waitForEntry(deadline) {
        return new Promise((resolve, reject) => {
            if (signal?.aborted) return reject(abortError());
            const timer = clock.setTimeout(finish, Math.max(0, deadline - clock.now()));
            const onAbort = () => { cleanup(); reject(abortError()); };
            signal?.addEventListener('abort', onAbort, { once: true });
            wake = finish;
            function cleanup() {
                wake = undefined;
                clock.clearTimeout(timer);
                signal?.removeEventListener('abort', onAbort);
            }
            function finish() {
                cleanup();
                resolve();
            }
        });
    }

    async function check(step, previous) {
        const pattern = step.expect ?? step.never;
        const readsStage = step.pixels || pattern.stage;
        const readsState = !readsStage;
        // The Player converges after delivery; a default visual window starts when it can be sampled.
        if (readsStage && !step.within) previous = { ...previous, at: Math.max(previous.at, clock.now()) };
        // An opening default state expect checks the settled Reaction without waiting a delivery horizon past its stamp.
        if (readsState && step.expect && !step.within && previous.settledAt !== undefined) previous = { ...previous, at: previous.settledAt };
        const [start, end] = checkWindow(step, previous);
        const deadline = end + (readsState ? DELIVERY_HORIZON_MS : 0);
        const windowStartDelivered = readsState ? start + DELIVERY_HORIZON_MS : Infinity;
        let nextSample = readsStage ? start : Infinity;
        let sampledThrough = -Infinity;
        let nextStageEntry = timeline.length;
        for (;;) {
            throwIfAborted();
            if (playerError) return { failure: playerFailure() };
            if (harnessFailure()) return { failure: harnessFailure() };
            const time = clock.now();
            if (readsState && time >= deadline && stateAdapter.pendingMessages) return { failure: 'incomplete Reaction: no Metric before the delivery deadline' };
            if (readsState) completeThrough = Math.max(completeThrough, time - DELIVERY_HORIZON_MS);
            const through = readsStage ? sampledThrough
                : Math.max(completeThrough, timeline.findLast((entry) => entry.kind === 'state')?.at ?? -Infinity);
            const outcome = checkOutcome(step, previous, timeline, through);
            if (outcome) return outcome;
            const stageChanged = pattern?.stage && timeline.slice(nextStageEntry).some((entry) => entry.kind === 'stage');
            if (time >= nextSample || (stageChanged && time >= start)) {
                nextStageEntry = timeline.length;
                const sample = step.pixels ? await sink.pixels(Object.keys(step.pixels)) : await sink.probe();
                observe({ kind: 'stage-sample', ...sample });
                sampledThrough = sample.at;
                nextSample = Math.min(clock.now() + SAMPLE_INTERVAL_MS, end);
                continue;
            }
            const horizonWake = time < windowStartDelivered ? windowStartDelivered : deadline;
            await waitForEntry(Math.min(horizonWake, deadline, nextSample));
        }
    }

    async function action(type, step, place) {
        const at = clock.now();
        const entryIndex = timeline.length - 1;
        switch (type) {
            case 'key':
                note({ kind: 'action', ...place, type, at, key: step.key });
                await sink.press(step.key);
                const pressed = timeline.slice(entryIndex + 1).find((entry) => entry.kind === 'player-key' && entry.key === step.key);
                return { at: pressed?.at ?? at, entryIndex, refs: [step.key] };
            case 'recognize': {
                const { topic, payload } = recognitionMessage(vars.svc, step.recognize);
                note({ kind: 'action', ...place, type, at, topic, payload });
                await sink.recognize(topic, payload);
                return { at, entryIndex, refs: [step.recognize.key, topic] };
            }
            case 'edit': {
                const publishedAt = await sink.edit(step.edit);
                const message = editMessage(vars.doc, step.edit);
                note({ kind: 'action', ...place, type, at: publishedAt, ...message });
                return { at: publishedAt, entryIndex, refs: [message.topic] };
            }
            case 'capture': {
                if (!takeCaptures) return { at: clock.now(), entryIndex: timeline.length - 1 };
                const file = `capture-${++captureCount}.png`;
                await sink.capture(file);
                note({ kind: 'capture', ...place, file });
                return { at: timeline.at(-1).at, entryIndex: timeline.length - 1 };
            }
            default:
                return { failure: 'unknown step type' };
        }
    }

    async function runStep({ step, type, stepIndex, previous }) {
        const place = { step: stepIndex, see: step.see };
        if (playerError) return { failure: playerFailure() };
        if (harnessFailure()) return { failure: harnessFailure() };
        onStep({ place: String(stepIndex + 1), stepIndex, type, step });
        try {
            throwIfAborted();
            if (!isCheck(type)) {
                if (type !== 'capture' || takeCaptures) {
                    if (beforeInput) await beforeInput({ stepIndex, type, step, place });
                    else if (pace) await pause(pace);
                }
                throwIfAborted();
                if (playerError) return { failure: playerFailure() };
                const outcome = await action(type, step, place);
                if (type !== 'capture') onInput({ stepIndex, type, step, place, outcome });
                return playerError ? { failure: playerFailure() } : harnessFailure() ? { failure: harnessFailure() } : outcome;
            }
            throwIfAborted();
            if (type === 'pixels' && !pixelChecks) {
                const outcome = { at: clock.now(), entryIndex: timeline.length - 1, unsampled: true };
                onCheck({ stepIndex, type, step, place, outcome });
                return outcome;
            }
            const outcome = await check(step, previous);
            const entry = timeline[outcome.entryIndex];
            if (entry?.media) {
                const file = `probe-${probes.length + 1}.json`;
                probes.push({ file, at: entry.at, ...place, media: entry.media });
                note({ kind: 'probe', at: entry.at, ...place, file, mediaCount: entry.media.length });
            }
            note({
                kind: 'assertion', ...place, type, at: outcome.at ?? clock.now(), decidedAt: clock.now(), outcome: outcome.failure ? 'fail' : 'pass',
                ...(outcome.entryIndex >= 0 && { entry: outcome.entryIndex }),
                observed: outcome.observed ?? {}, ...(outcome.failure && { reason: outcome.failure }),
            });
            onCheck({ stepIndex, type, step, place, outcome });
            return outcome;
        } catch (err) {
            if (isAbortError(err)) throw err;
            return { failure: err.message };
        }
    }

    async function execute(steps) {
        const cursor = { at: clock.now(), entryIndex: timeline.length - 1, ...(settledAt !== undefined && { settledAt }) };
        const runner = scenarioSteps(steps, cursor, { continueOnFailure });
        let next = runner.next();
        while (!next.done) {
            const step = next.value;
            const outcome = await runStep(step);
            if (outcome.failure) failures.push({ step: step.stepIndex, type: step.type, reason: outcome.failure });
            next = runner.next(outcome);
        }
        if (!next.value.ok) return continueOnFailure ? { ...next.value, failures } : next.value;
        return failures.length ? { ok: false, failures } : { ok: true };
    }

    async function settle({ from, bundle, player, openingCanvases }) {
        const state = opening({ ...vars, bundle, player, openingCanvases });
        const deadline = clock.now() + OPEN_TIMEOUT_MS;
        let index = from;
        while (!playerError) {
            throwIfAborted();
            if (harnessFailure()) return { ok: false, reason: harnessFailure() };
            const end = timeline.length;
            while (index < end) state.record(timeline[index++]);
            const waiting = state.waitingFor();
            if (!waiting.length) {
                settledAt = timeline.findLast((entry) => entry.kind === 'state')?.at;
                note({ kind: 'settled' });
                return { ok: true };
            }
            if (clock.now() >= deadline) return { ok: false, reason: `the document did not settle within ${OPEN_TIMEOUT_MS} ms, waiting for ${waiting.join(', ')}` };
            await waitForEntry(deadline);
        }
        return { ok: false, reason: playerFailure() };
    }

    return { record, observe, execute, settle, timeline, probes, get failure() { return harnessFailure(); } };
}
