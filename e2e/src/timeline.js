import { mkdir, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

const PAYLOAD_WIDTH = 160;

export const REACTION_SPAN = 'reaction';
export const WORK_COUNTS = ['messages', 'linksChecked', 'linksFired', 'transitions', 'followUps'];

export function timelineTable(timeline, start) {
    const lines = ['    +ms  who      what'];
    for (const entry of timeline) {
        const [who, what] = describe(entry, start);
        const see = entry.see ?? entry.label;
        lines.push(`${sinceStart(entry, start)}  ${who.padEnd(7)}  ${what}${see === undefined ? '' : ` — ${see}`}`);
    }
    return lines.join('\n') + '\n';
}

const sinceStart = (entry, start) => (entry.at - start).toFixed(1).padStart(7);

function describe(entry, start) {
    switch (entry.kind) {
        case 'launch-request':
        case 'restore-request':
            return ['harness', `${entry.kind === 'launch-request' ? 'launch' : 'restore'} ${entry.app || '(no app)'}`];
        case 'launch-publish':
            return ['launcher', `publish currentApp ${entry.app}`];
        case 'player-ready':
            return ['player', `ready as ${entry.player}`];
        case 'player-key':
            return ['player', `keydown ${entry.key}`];
        case 'player-publish':
            return ['player', `publish ${entry.key} on ${entry.topic}`];
        case 'player-receive':
            return ['player', `receive ${entry.topic}${entry.retained ? ' (retained)' : ''} ${clip(entry.payload)}`];
        case 'settled':
            return ['harness', 'document settled'];
        case 'broker':
            return [entry.from ?? 'broker', `${entry.topic}${entry.retained ? ' (retained)' : ''} ${clip(entry.payload)}`];
        case 'action': {
            if (entry.type === 'key' && entry.key) return ['harness', `${entry.type} ${entry.key} in the browser${within(entry)}`];
            return ['harness', `${entry.type} ${entry.topic}${entry.retain ? ' (retained)' : ''} ${clip(entry.payload)}${within(entry)}`];
        }
        case 'step': {
            const detail = entry.reason ? `: ${entry.reason}` : entry.entry === undefined ? '' : ` #${entry.entry + 1}`;
            return ['runner', `step ${stepPlace(entry)} ${entry.type}: ${entry.outcome}${detail}`];
        }
        case 'assertion': {
            const detail = entry.reason ? `: ${entry.reason}` : ` ${clip(JSON.stringify(entry.observed))}`;
            const decided = entry.decidedAt === undefined ? '' : `, decided +${(entry.decidedAt - start).toFixed(1)}`;
            return ['runner', `step ${stepPlace(entry)} ${entry.type} assertion${decided}: ${entry.outcome}${detail}`];
        }
        case 'stage':
            return ['stage', describeStage(entry)];
        case 'stage-sample':
            return ['stage', entry.media ? `sampled ${entry.media.length} media` : `pixels ${clip(JSON.stringify(entry.pixels))}`];
        case 'state':
            return ['state', `document state${entry.ref === undefined ? '' : ` after ${describeRef(entry.ref)}`} (${Object.keys(entry.state).length - 1} wire paths, ${Object.keys(entry.state.editResults).length} edit results), received +${(entry.receivedAt - start).toFixed(1)}`];
        case 'metric':
            return ['engine', describeMetric(entry, start)];
        case 'console':
            return ['console', `${entry.level}: ${entry.text}`];
        case 'probe':
            return ['harness', `probe of ${entry.mediaCount} media into ${entry.file}${entry.reads > 1 ? `, after ${entry.reads} reads` : ''}${within(entry)}`];
        case 'capture':
            return ['harness', `capture into ${entry.file}${within(entry)}`];
        default:
            return [entry.kind, JSON.stringify(entry)];
    }
}

function within(entry) {
    return entry.place ? ` (step ${entry.place})` : '';
}

function describeStage(entry) {
    switch (entry.change) {
        case 'attach':
            return `${entry.path} attached`;
        case 'draw':
            return `${entry.path} drawn`;
        case 'detach':
            return `${entry.path} removed`;
        default:
            return `${entry.path} ${entry.change}: ${clip(entry.style ?? '')}`;
    }
}

export function describeRef(ref) {
    return ref && typeof ref === 'object' ? `${ref.timer} timer of ${ref.owner}` : ref;
}

function describeMetric(entry, start) {
    const at = (ms) => `+${(ms - start).toFixed(1)}`;
    const stamps = ['now', 'startedAt', 'fetchedAt', 'parsedAt', 'validatedAt', 'boundAt', 'steppedAt', 'endedAt']
        .filter((name) => Number.isFinite(entry[name]))
        .map((name) => `${name} ${at(entry[name])}`);
    const work = WORK_COUNTS
        .filter((name) => Number.isInteger(entry[name]))
        .map((name) => `${name} ${entry[name]}`);
    return `metric ${entry.metric}${entry.ref ? ` of ${describeRef(entry.ref)}` : ''} in ${entry.app}: ${[...stamps, ...work].join(', ')}`;
}

function stepPlace(entry) {
    return entry.place ?? entry.step + 1;
}

function clip(payload) {
    const text = payload === '' ? '(empty)' : String(payload);
    return text.length > PAYLOAD_WIDTH ? `${text.slice(0, PAYLOAD_WIDTH)}…` : text;
}

function byStamp(timeline) {
    const ordered = timeline.map((entry, index) => ({ entry, index })).sort((a, b) => a.entry.at - b.entry.at);
    const positions = new Map(ordered.map(({ index }, position) => [index, position]));
    return ordered.map(({ entry }) => entry.entry === undefined ? entry : { ...entry, entry: positions.get(entry.entry) });
}

export async function writeRun(dir, run) {
    const { probes, timeline, ...rest } = run;
    const ordered = byStamp(timeline);
    await mkdir(dir, { recursive: true });
    await writeFile(join(dir, 'timeline.json'), JSON.stringify({ ...rest, timeline: ordered }, null, 2) + '\n');
    await writeFile(join(dir, 'timeline.txt'), header(run) + timelineTable(ordered, run.startedAt));
    await writeFile(join(dir, 'console.txt'), consoleText(ordered, run.startedAt));
    for (const { file, ...probe } of probes) await writeFile(join(dir, file), JSON.stringify(probe, null, 2) + '\n');
}

function consoleText(timeline, start) {
    return timeline
        .filter((entry) => entry.kind === 'console')
        .map((entry) => `${sinceStart(entry, start)}  ${entry.level.padEnd(7)}  ${entry.text}${entry.location ? `  (${entry.location})` : ''}\n`)
        .join('');
}

function header(run) {
    const result = run.result.ok ? 'pass' : `FAIL: ${run.result.reason}`;
    return `${run.scenario} (${run.bundle}): ${result}\nstarted ${new Date(run.startedAt).toISOString()}\n\n`;
}
