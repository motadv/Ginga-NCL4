import { createBrokerDecoder, parsePayload } from './state.js';
import { REACTION_SPAN, WORK_COUNTS } from './timeline.js';

export function measurePaths({ scenario, bundle, timeline }, { doc, svc, displayTopic }) {
    const launch = timeline.find((entry) => entry.kind === 'launch-request');
    if (!launch) return [];
    const restoreAt = timeline.find((entry) => entry.kind === 'restore-request')?.at ?? Infinity;
    const entries = timeline.filter((entry) => entry.at >= launch.at && entry.at < restoreAt);
    const { reactions, reactionsByMessage, inputByReaction } = reactionOutputs(entries, bundle, doc, svc);
    const publishedAt = entries.find((entry) => entry.kind === 'launch-publish')?.at;
    const load = entries.find((entry) => entry.kind === 'metric' && entry.metric === 'load' && entry.app === bundle);
    const player = timeline.find((entry) => entry.kind === 'player-ready')?.player;
    const start = player && reactions.find((metric) => metric.ref === displayTopic(player) &&
        metric.now >= (load?.endedAt ?? Math.floor(launch.at)));
    const { changesByReaction, openingDraws } = stageChanges(entries, reactionsByMessage, start, doc, svc);
    const opening = pathSamples(scenario, 'open', bundle, null, start, [
        ['harness→launcher', launch.at, publishedAt],
        ['launcher→broker→engine', publishedAt, load?.startedAt],
        ['load:fetch', load?.startedAt, load?.fetchedAt],
        ['load:parse', load?.fetchedAt, load?.parsedAt],
        ['load:rules', load?.parsedAt, load?.validatedAt],
        ['load:bind', load?.validatedAt, load?.endedAt],
    ], openingDraws.length ? openingDraws : changesByReaction.get(start), launch.at);

    const inputs = entries.filter((entry) => entry.kind === 'action' && ['key', 'recognize', 'edit'].includes(entry.type));
    const used = new Set();
    return opening.concat(inputs.flatMap((action, index) => {
        const until = inputs[index + 1]?.at ?? Infinity;
        const { type, step, topic, payload } = action;
        const data = parsePayload(payload);
        const key = action.key ?? data?.key;
        const press = type === 'key' ? entries.find((entry) => entry.kind === 'player-key' && entry.key === key && entry.at >= action.at && entry.at < until) : undefined;
        const publish = press && entries.find((entry) => entry.kind === 'player-publish' && entry.key === key && entry.at >= press.at && entry.at < until);
        const sent = type === 'key' ? publish?.at : action.at;
        const ref = type === 'edit' ? topic : key;
        const input = type === 'edit' ? data?.id : key;
        const metric = reactions.find((entry) => {
            if (used.has(entry) || entry.ref !== ref || entry.now < Math.floor(sent ?? action.at)) return false;
            const wireInput = inputByReaction.get(entry);
            return !wireInput || (wireInput.type === type && wireInput.input === input && (type === 'key' || wireInput.topic === topic));
        });
        if (metric) used.add(metric);
        const before = type === 'key' ? [
            ['page:key', press?.at, sent],
            ['page→broker→engine', sent, metric?.now],
        ] : [['harness→broker→engine', sent, metric?.now]];
        return pathSamples(scenario, type, input, step + 1, metric, before, changesByReaction.get(metric), press?.at ?? sent);
    }));
}

function reactionOutputs(entries, bundle, doc, svc) {
    const reactions = [];
    const reactionsByMessage = new Map();
    const inputByReaction = new Map();
    const inputsByRef = new Map();
    let pendingMessages = [];
    const decoder = createBrokerDecoder({ doc, svc });
    for (const entry of entries) {
        const decoded = entry.kind === 'broker' ? decoder.decode(entry) : undefined;
        if (entry.kind === 'broker' && !entry.retained) {
            const input = decoded.input;
            if (input) {
                if (!inputsByRef.has(input.ref)) inputsByRef.set(input.ref, []);
                inputsByRef.get(input.ref).push(input);
            } else if (decoded.projection || decoded.messages.length) {
                pendingMessages.push(entry);
            }
        }
        if (entry.kind !== 'metric' || entry.metric !== REACTION_SPAN || entry.app !== bundle) continue;
        reactions.push(entry);
        const input = inputsByRef.get(entry.ref)?.shift();
        if (input) inputByReaction.set(entry, input);
        for (const { topic, payload } of pendingMessages) {
            const key = JSON.stringify([topic, payload]);
            if (!reactionsByMessage.has(key)) reactionsByMessage.set(key, []);
            reactionsByMessage.get(key).push(entry);
        }
        pendingMessages = [];
    }
    return { reactions, reactionsByMessage, inputByReaction };
}

function stageChanges(entries, reactionsByMessage, start, doc, svc) {
    const changesByReaction = new Map();
    const openingDraws = [];
    const settledAt = entries.find((entry) => entry.kind === 'settled')?.at ?? Infinity;
    const latestReceipt = new Map();
    const attachments = new Map();
    const decoder = createBrokerDecoder({ doc, svc });

    function received(path, receipt) {
        latestReceipt.set(path, receipt);
        const attachment = attachments.get(path);
        if (attachment && attachment.receipt.metric === receipt.metric) attachment.receipt = receipt;
    }

    for (const entry of [...entries].sort((a, b) => a.at - b.at)) {
        if (entry.kind === 'player-receive') {
            const { messages } = decoder.decode(entry);
            if (!entry.retained) {
                const metric = reactionsByMessage.get(JSON.stringify([entry.topic, entry.payload]))?.shift();
                for (const message of messages) {
                    if (message.path && message.kind !== 'canvas-read') received(message.path, { metric, at: entry.at, kind: message.kind });
                }
            }
        }
        if (entry.kind !== 'stage') continue;
        const receipt = latestReceipt.get(entry.path);
        if (entry.change === 'attach' && receipt) attachments.set(entry.path, { receipt, stage: entry.at });
        if (entry.change === 'detach') attachments.delete(entry.path);
        const attachment = attachments.get(entry.path);
        const draw = entry.change === 'draw';
        if (draw) {
            attachments.delete(entry.path);
            if (start && attachment?.receipt.metric === start && entry.at <= settledAt) {
                openingDraws.push(drawnChange(attachment.receipt, attachment.stage, entry.at));
            }
        }
        if (entry.change === 'style' && attachment && attachment.receipt.metric === receipt?.metric) attachment.stage = entry.at;
        const cause = draw && receipt?.kind !== 'canvas' ? attachment?.receipt ?? receipt : receipt;
        if (!cause?.metric) continue;
        if (!changesByReaction.has(cause.metric)) changesByReaction.set(cause.metric, []);
        const change = draw && attachment?.receipt === cause
            ? drawnChange(cause, attachment.stage, entry.at)
            : { receive: cause.at, stage: entry.at };
        changesByReaction.get(cause.metric).push(change);
    }
    return { changesByReaction, openingDraws };
}

function drawnChange(receipt, stage, drawn) {
    return { receive: receipt.at, stage, drawn };
}

function pathSamples(scenario, path, input, step, metric = {}, before, changes = [], origin) {
    const { now, startedAt, steppedAt, endedAt, messages } = metric;
    const ending = changes.at(-1);
    const segments = [
        ...before,
        ['engine:wait', now, startedAt],
        ['engine:kernel', startedAt, steppedAt],
        ['engine:publish', steppedAt, endedAt],
        ['engine→broker→player', steppedAt, ending?.receive],
        ['player→stage', ending?.receive, ending?.stage],
        ['stage→drawn', ending?.stage, ending?.drawn],
    ];
    const total = ['total', origin ?? now, ending?.drawn ?? ending?.stage ?? steppedAt];
    return [...segments, total].flatMap(([segment, start, end]) => {
        if (!Number.isFinite(start) || !Number.isFinite(end)) return [];
        // The Engine truncates stamps to whole milliseconds.
        const from = Math.floor(start);
        const to = Math.floor(end);
        if (to < from) return [];
        const counts = segment === 'total'
            ? Object.fromEntries(WORK_COUNTS.filter((name) => Number.isInteger(metric[name])).map((name) => [name, metric[name]]))
            : {};
        return [{ scenario, path, input, step, segment, from, to, ms: to - from, messages, ...counts }];
    });
}
