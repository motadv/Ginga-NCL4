import { createBrokerDecoder, displayReference } from './state.js';
import { REACTION_SPAN } from './timeline.js';

export const OPEN_TIMEOUT_MS = 10000;

export function opening({ svc, doc, bundle, player, openingCanvases }) {
    let bodyStarted = false;
    const display = displayReference(svc, player);
    const starts = new Map();
    const preparations = new Map();
    const canvases = new Set(openingCanvases);
    const drawn = new Set();
    const decoder = createBrokerDecoder({ doc, svc });

    function playerMessage(message) {
        if (message.kind !== 'target') return;
        const { path, target } = message;
        if (target.prepared) preparations.set(path, false);
        if (target.prepared === null) preparations.delete(path);
        if (target.restart) {
            preparations.delete(path);
            const mime = target.media.mime;
            starts.set(path, { hasElementToDraw: !mime?.startsWith('audio/') && !/NCLua$/i.test(mime) });
        }
        if (target.state === 'SLEEPING') {
            starts.delete(path);
            preparations.delete(path);
            canvases.delete(path);
            drawn.delete(path);
        }
    }

    function record(entry) {
        if (entry.kind === 'metric' && entry.metric === REACTION_SPAN && entry.app === bundle) {
            if (entry.ref === display) bodyStarted = true;
            const start = starts.get(entry.ref);
            if (start?.aborted) starts.delete(entry.ref);
            else if (start?.reported) start.processed = true;
            if (preparations.get(entry.ref)) preparations.delete(entry.ref);
        }
        if (entry.kind === 'stage' && entry.change === 'draw') drawn.add(entry.path);
        if (entry.kind === 'broker') {
            const decoded = decoder.decode(entry);
            if (!entry.retained) broker(decoded);
        }
    }

    function broker({ messages, report }) {
        for (const message of messages) {
            playerMessage(message);
            if (message.kind === 'canvas') canvases.add(message.path);
        }
        if (!report) return;
        const start = starts.get(report.path);
        if (start && report.event === 'presentationEvent' && report.report === 'displayBegan') start.reported = true;
        if (report.event === 'preparationEvent' && (report.transition === 'stops' || report.transition === 'aborts')) {
            if (preparations.has(report.path)) preparations.set(report.path, true);
            if (start && report.transition === 'aborts') start.aborted = true;
        }
    }

    function waitingFor() {
        const waiting = [];
        if (!bodyStarted) waiting.push('the document to start');
        for (const [path, start] of starts) {
            if (!start.processed || (start.hasElementToDraw && !drawn.has(path))) waiting.push(path + ' to draw');
        }
        for (const path of canvases.keys()) if (!drawn.has(path)) waiting.push(path + ' to draw its canvas');
        for (const path of preparations.keys()) waiting.push(path + ' to finish preparing');
        return waiting;
    }

    return { record, waitingFor };
}
