import { abortError, isAbortError } from './run.js';
import { checkWindow } from './runner.js';
import { PACES } from './pace.js';

// Consecutive steps showing the same thing are one instruction to a viewer.
export function groupInstructions(steps) {
    const lines = [];
    for (const [index, step] of steps.entries()) {
        const last = lines.at(-1);
        if (last?.see === step.see) {
            last.steps.push(index);
            last.last = index;
        } else lines.push({ see: step.see, steps: [index], last: index });
    }
    return lines;
}

export function citations(tests) {
    return [...String(tests).matchAll(/\(([^()]*)\)/g)].map(([, citation]) => citation.trim()).filter(Boolean).join(' · ');
}

export const metaLine = (scenario) => [scenario.id, citations(scenario.tests)].filter(Boolean).join(' · ');

const UNKNOWN = '✳️';
const RECOGNITIONS = { handPose: { icon: '✋', source: 'hand pose', quote: false }, voice: { icon: '🎤', source: 'voice', quote: true } };

// The remote's screen shows the value beside its source's icon; only the generic icon needs the source named.
export function describeInput(type, step) {
    const inputDescription = (icon, source, value) => {
        const line = `${source} · ${value}`;
        return { icon, value, line, screen: icon === UNKNOWN ? line : value };
    };
    if (type === 'key') return inputDescription('⌨️', 'key', step.key);
    if (type === 'recognize') {
        const { modality, key } = step.recognize;
        const known = RECOGNITIONS[modality];
        if (!known) return inputDescription(UNKNOWN, modality, key);
        return inputDescription(known.icon, known.source, known.quote ? `"${key}"` : key);
    }
    if (type === 'edit') {
        const { command, parentId, nodeId } = step.edit;
        const target = parentId ?? nodeId;
        return inputDescription('📡', 'broadcast edit', target ? `${command} → ${target}` : command);
    }
    return inputDescription(UNKNOWN, type, '');
}

export function describeCheck(type, step) {
    if (type === 'pixels') return `pixels ${Object.entries(step.pixels).map(([point, colour]) => `${point} ${colour}`).join(', ')}`;
    const pattern = Object.entries(step[type]).map(([path, value]) => path === 'stage'
        ? Object.entries(value).map(([media, look]) => `stage ${media} ${compact(look)}`).join(', ')
        : `${path} = ${compact(value)}`).join(', ');
    if (type !== 'never') return `${type} ${pattern}`;
    const [from, to] = checkWindow(step, { at: 0 });
    return `never ${pattern} for ${to - from} ms`;
}

const compact = (value) => JSON.stringify(value).replace(/([,:])(?=\S)/g, '$1 ');

export const defaultWatchScenarios = (scenarios) => scenarios.filter((scenario) => scenario.bundle.startsWith('tv-') && scenario.disabled === undefined);

export class WatchRun {
    constructor({ control, clock }) {
        this.control = control;
        this.clock = clock;
        this.speed = 'normal';
        this.ending = null;
        this.speedChanged = false;
        this.replay = null;
        this.replayAborter = null;
        this.wakers = new Set();
        control.onEvent((event) => this.handle(event));
    }

    get signal() { return this.replayAborter.signal; }

    runOptions() {
        return {
            signal: this.signal,
            continueOnFailure: true,
            takeCaptures: false,
            // Sampling pixels screenshots the Player, which visibly disturbs the page a person is watching.
            pixelChecks: false,
            onStep: (step) => this.onStep(step),
            beforeInput: (step) => this.beforeInput(step),
            onInput: (step) => this.onInput(step),
            onCheck: (step) => this.onCheck(step),
        };
    }

    begin(scenario, position) {
        this.replayAborter?.abort();
        this.replayAborter = new AbortController();
        this.ending = null;
        this.speedChanged = false;
        const lines = groupInstructions(scenario.steps);
        this.replay = {
            lines,
            lineOf: lines.flatMap(({ steps }, line) => steps.map(() => line)),
            outcomes: lines.map(() => undefined),
            current: undefined,
            startedAt: undefined,
        };
        this.control.begin({
            id: scenario.id,
            title: scenario.title,
            tests: scenario.tests,
            meta: metaLine(scenario),
            position,
            steps: scenario.steps.length,
            lines: lines.map(({ see }) => see),
            speed: this.speed,
        });
        return this;
    }

    setStart(at) {
        if (this.replay) this.replay.startedAt = at;
    }

    handle(event) {
        switch (event.type) {
            case 'speed':
                if (PACES[event.speed] === undefined) return;
                this.speed = event.speed;
                this.speedChanged = true;
                break;
            case 'again':
                return this.stop('restart');
            case 'done':
                return this.stop('done');
            case 'closed':
                return this.stop('closed');
            default:
                return;
        }
        this.wake();
    }

    stop(reason) {
        this.ending ??= reason;
        this.replayAborter?.abort();
        this.wake();
    }

    throwIfStopped() {
        if (this.ending) throw abortError();
    }

    wake() {
        const wakers = this.wakers;
        this.wakers = new Set();
        for (const waker of wakers) waker();
    }

    wait() {
        return new Promise((resolve) => this.wakers.add(resolve));
    }

    sleep(ms) {
        return new Promise((resolve) => {
            const waker = () => {
                this.clock.clearTimeout(timer);
                resolve();
            };
            const timer = this.clock.setTimeout(() => {
                this.wakers.delete(waker);
                resolve();
            }, ms);
            this.wakers.add(waker);
        });
    }

    onStep({ stepIndex, type }) {
        if (!this.replay) return;
        const line = this.replay.lineOf[stepIndex];
        if (this.replay.current !== undefined && line !== this.replay.current) this.setOutcome(this.replay.current, 'done');
        this.replay.current = line;
        this.control.step({ line, step: stepIndex + 1 });
        if (type === 'expect' || type === 'never' || type === 'pixels') this.control.waiting({ kind: 'check' });
    }

    onInput({ stepIndex, type, step, outcome }) {
        const { icon, line, screen } = describeInput(type, step);
        this.control.input({ at: this.seconds(outcome.at), type, key: type === 'key' ? step.key : undefined, icon, line, screen });
        if (stepIndex === this.lastStepOf(stepIndex)) this.setOutcome(this.replay.lineOf[stepIndex], 'done');
    }

    onCheck({ stepIndex, type, step, outcome }) {
        const ok = !outcome.failure;
        this.control.check({ at: this.seconds(outcome.at ?? this.clock.now()), ok, sampled: !outcome.unsampled, what: describeCheck(type, step), reason: outcome.failure });
        if (!ok) this.setOutcome(this.replay.lineOf[stepIndex], 'failed');
        else if (stepIndex === this.lastStepOf(stepIndex)) this.setOutcome(this.replay.lineOf[stepIndex], 'done');
        this.control.waiting({ kind: 'idle' });
    }

    // Waits the speed's pace before an input, measured again against the new pace when the speed changes.
    async beforeInput() {
        if (!this.replay) return;
        this.speedChanged = false;
        let elapsed = 0;
        try {
            for (;;) {
                this.throwIfStopped();
                const wait = PACES[this.speed] - elapsed;
                if (wait <= 0) return;
                this.control.waiting({ kind: 'input', ms: wait });
                const from = this.clock.now();
                await this.sleep(wait);
                elapsed += this.clock.now() - from;
                this.throwIfStopped();
                if (!this.speedChanged) return;
                this.speedChanged = false;
            }
        } finally {
            this.control.waiting({ kind: 'idle' });
        }
    }

    finish(run) {
        if (!this.replay) return;
        const { result } = run;
        const { current } = this.replay;
        if (result.reason) {
            this.control.check({ at: this.seconds(this.clock.now()), ok: false, what: 'the replay stopped', reason: result.reason });
            this.setOutcome(current ?? 0, 'failed');
        } else if (current !== undefined) this.setOutcome(current, 'done');
        this.control.end({ failures: failureCount(result) });
    }

    async waitForChoice() {
        while (!this.ending) await this.wait();
        return this.ending;
    }

    seconds(at) {
        const { startedAt } = this.replay ?? {};
        return Number.isFinite(startedAt) ? Number(((at - startedAt) / 1000).toFixed(2)) : 0;
    }

    lastStepOf(stepIndex) {
        return this.replay.lines[this.replay.lineOf[stepIndex]].last;
    }

    setOutcome(line, outcome) {
        if (!this.replay || this.replay.outcomes[line] === 'failed') return;
        this.replay.outcomes[line] = outcome;
        this.control.line({ index: line, outcome });
    }
}

export async function runWatch({ scenarios, control, runScenario, clock, print = console.log }) {
    const watch = new WatchRun({ control, clock });
    for (const [index, scenario] of scenarios.entries()) {
        for (;;) {
            watch.begin(scenario, scenarios.length > 1 ? `Scenario ${index + 1} of ${scenarios.length}` : '');
            let run;
            try {
                run = await runScenario(scenario, { watch });
            } catch (err) {
                if (!isAbortError(err)) throw err;
            }
            if (!watch.ending) {
                watch.finish(run);
                print(playedLine(scenario, run));
                await watch.waitForChoice();
            }
            if (watch.ending === 'closed') return 0;
            if (watch.ending === 'done') break;
        }
    }
    return 0;
}

const failureCount = (result) => result?.failures?.length ?? (result?.ok === false ? 1 : 0);

const playedLine = ({ id, name }, run) => `${id} ${name}: ${failureCount(run.result)} ✗`;
