import { createWire } from '../../player/src/transport/wire.js';

const EVENTS = '(presentationEvent|preparationEvent|attributionEvent|selectionEvent/[^/]+)';
const eventTopic = new RegExp(`^(.+)/${EVENTS}/(state|occurrences|prepared|user|value|actionNotification)$`);

export function stateKey(key) {
    if (key === 'nodes' || key === 'head') return { leaf: key };
    const event = key.match(eventTopic);
    if (event) return { path: event[1], event: event[2].split('/')[0], leaf: event[3] };
    if (/^.+\/(interfaces|focus)$/.test(key)) return { path: key.slice(0, key.lastIndexOf('/')), leaf: key.split('/').at(-1) };
    return null;
}

export function createStateAdapter({ doc, svc, emit }) {
    const app = doc?.slice(svc.length + 1, -4);
    let state = { editResults: {} };
    let pending = [];
    let active = true;
    let failure;

    function publish(at, receivedAt = at, ref) {
        emit({ kind: 'state', at, receivedAt, state, ...(ref !== undefined && { ref }) });
    }

    function apply(changes) {
        const next = { ...state, editResults: { ...state.editResults } };
        for (const { key, payload } of changes) {
            if (key === 'edit/result') {
                const result = JSON.parse(payload);
                if (typeof result.id === 'string' && result.id) next.editResults = { ...next.editResults, [result.id]: result };
            } else if (payload === '') delete next[key];
            else next[key] = JSON.parse(payload);
        }
        state = next;
    }

    function record({ topic, payload, retained, at }) {
        if (topic === `${svc}/currentApp`) {
            state = { editResults: {} };
            pending = [];
            failure = undefined;
            active = payload.trim() === app;
            publish(at);
            return;
        }
        if (!active || failure) return;
        try {
            if (topic === `${svc}/metrics`) {
                const metric = JSON.parse(payload);
                if (metric.kind !== 'reaction' || metric.app !== app) return;
                if (!Number.isFinite(metric.now) || !Number.isSafeInteger(metric.messages) || metric.messages < 0) throw new Error('invalid Reaction Metric');
                if (metric.messages !== pending.length) throw new Error(`Reaction received ${pending.length} messages, Metric declares ${metric.messages}`);
                apply(pending.filter(({ key }) => !key.endsWith('/actionNotification')));
                pending = [];
                publish(metric.now, at, metric.ref);
                return;
            }
            if (!topic.startsWith(doc + '/')) return;
            const key = topic.slice(doc.length + 1);
            if (key !== 'edit/result' && !stateKey(key)) return;
            if (retained) {
                apply([{ key, payload }]);
                publish(at);
            } else pending.push({ key, payload });
        } catch (err) {
            failure = err.message;
        }
    }

    return { record, get pendingMessages() { return pending.length; }, get state() { return state; }, get failure() { return failure; } };
}

export function recognitionMessage(svc, { modality, key }) {
    return { topic: `${svc}/multimodal/${modality}RecognitionEvent/eventNotification`, payload: JSON.stringify({ transition: 'starts', key }) };
}

export function editMessage(doc, edit) {
    return { topic: `${doc}/edit`, payload: JSON.stringify(edit) };
}

export function displayReference(svc, player) { return `${svc}/display/${player}`; }

export function brokerObservation(message, { doc, svc }) {
    const { topic, payload, at } = message;
    if (topic === `${svc}/metrics`) {
        const metric = parsePayload(payload);
        if (typeof metric?.kind === 'string' && [metric.startedAt, metric.endedAt].every(Number.isFinite)) {
            const { kind, ...fields } = metric;
            return { ...fields, metric: kind, kind: 'metric', at };
        }
    }
    const player = topic.startsWith(doc + '/') && /\/(event|display)Notification$/.test(topic);
    return { kind: 'broker', ...message, ...(player && { from: 'player' }) };
}

function brokerInput({ topic, payload }, { doc, svc }) {
    const data = parsePayload(payload);
    if (topic === `${doc}/edit`) return { topic, ref: topic, type: 'edit', input: data?.id };
    if (topic === `${doc}/keyEvent/eventNotification` && data?.key) {
        return { topic, ref: data.key, type: data.transition === 'starts' ? 'key' : 'release', input: data.key };
    }
    if (topic.startsWith(`${svc}/multimodal/`) && data?.key) return { topic, ref: data.key, type: 'recognize', input: data.key };
}

export function createBrokerDecoder({ doc, svc }) {
    let nodes = new Map();
    let messages = [];
    const wire = createWire({ doc, receive: (message) => messages.push(message) });
    function decode(entry) {
        messages = [];
        const { topic, payload, retained } = entry;
        const key = topic.startsWith(doc + '/') ? topic.slice(doc.length + 1) : undefined;
        const data = parsePayload(payload);
        if (key === 'nodes' && (data === null || Array.isArray(data))) {
            const body = data?.find((node) => node.type === 'body')?.id;
            nodes = new Map((data ?? []).map((node) => [node.type === 'body' || !body ? node.id : `${body}/${node.id}`, node.id]));
        }
        wire.receive(topic, payload, { retained });
        const notification = key?.match(/^(.+)\/(presentationEvent|preparationEvent)\/(eventNotification|displayNotification)$/);
        const report = notification && nodes.has(notification[1])
            ? { path: nodes.get(notification[1]), event: notification[2], ...data } : undefined;
        return { messages, report, input: brokerInput(entry, { doc, svc }), projection: key === 'edit/result' || !!stateKey(key ?? '') };
    }
    return { decode };
}

export function parsePayload(text) {
    try { return text === '' ? null : JSON.parse(text); } catch { return undefined; }
}
