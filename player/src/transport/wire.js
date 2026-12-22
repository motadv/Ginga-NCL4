export function createWire({ doc, receive }) {
    let nodes = new Map();
    const values = new Map();
    const occurrences = new Map();
    const states = new Map();
    const flags = new Map();
    const interfaces = new Map();
    const awaitingNodes = new Map();

    function target(path, target, topic) { receive({ kind: 'target', path, target, topic }); }
    function media(path, anchor, from = 0) {
        const node = nodes.get(path);
        return { path: node.id, mime: node.mime, src: node.src, properties: { ...values.get(path) }, anchor, from };
    }
    function focus(path, topic) {
        const state = flags.get(path);
        const p = values.get(path) ?? {};
        receive({ kind: 'focus', path: nodes.get(path).id, topic, focus: state ? {
            path: nodes.get(path).id, state,
            borderColor: state === 'selected' ? p.selBorderColor : p.focusBorderColor,
            borderWidth: p.focusBorderWidth, borderTransparency: p.focusBorderTransparency,
            src: state === 'selected' ? p.focusSelSrc : p.focusSrc,
        } : null });
    }
    function setNodes(list) {
        const body = list.find((n) => n.type === 'body')?.id;
        const next = new Map(list.map((n) => [n.type === 'body' || !body ? n.id : `${body}/${n.id}`, n]));
        for (const [path, node] of nodes) {
            if (next.has(path)) continue;
            target(node.id, { state: 'SLEEPING', prepared: null });
            receive({ kind: 'focus', path: node.id, focus: null });
            values.delete(path);
            occurrences.delete(path);
            states.delete(path);
            flags.delete(path);
            interfaces.delete(path);
        }
        nodes = next;
        const waiting = [...awaitingNodes];
        awaitingNodes.clear();
        for (const [topic, text] of waiting) input(topic, text, { retained: true });
    }
    function input(topic, text, { retained = false } = {}) {
        if (!topic.startsWith(`${doc}/`)) return;
        let payload;
        try { payload = text === '' ? null : JSON.parse(text); } catch { return; }
        const suffix = topic.slice(doc.length + 1);
        if (suffix === 'nodes') { if (payload === null || Array.isArray(payload)) setNodes(payload ?? []); return; }
        if (suffix === 'head') { receive({ kind: 'fonts', fonts: payload?.fonts ?? [], topic }); return; }
        let path = suffix;
        while (path && !nodes.has(path)) path = path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '';
        // Retained topics arrive in no set order, so a value may come before the node list that names its node.
        if (!path) { if (retained) awaitingNodes.set(topic, text); return; }
        const node = nodes.get(path);
        const rest = suffix.slice(path.length + 1).split('/');
        if (rest.length === 1 && rest[0] === 'interfaces') {
            if (payload === null || Array.isArray(payload)) interfaces.set(path, new Set((payload ?? []).map((entry) => entry.id)));
            return;
        }
        if (rest.length === 1 && rest[0] === 'focus') {
            if (payload !== null && !['focused', 'selected'].includes(payload)) return;
            flags.set(path, payload);
            focus(path, topic);
            return;
        }
        if (rest[0] === 'canvas' && (rest.length === 1 || (rest.length === 2 && rest[1] === 'read'))) {
            if (rest.length === 2 && rest[1] === 'read' && payload?.op) receive({ kind: 'canvas-read', path: node.id, read: payload, topic });
            else if (rest.length === 1 && Array.isArray(payload?.ops)) receive({ kind: 'canvas', path: node.id, batch: payload, topic });
            return;
        }
        let anchor = '';
        const events = ['presentationEvent', 'preparationEvent', 'attributionEvent', 'selectionEvent'];
        if (!events.includes(rest[0]) || (events.includes(rest[1]) &&
            (rest[0] !== 'selectionEvent' || rest.length === 4 || interfaces.get(path)?.has(rest[0])))) anchor = rest.shift();
        if (rest.length !== 2) return;
        const [event, leaf] = rest;
        if (event === 'attributionEvent' && leaf === 'value' && anchor) {
            const p = values.get(path) ?? {};
            if (payload === null) delete p[anchor]; else p[anchor] = payload;
            values.set(path, p);
            if (node.type !== 'media') return;
            if (anchor === 'currentTime') {
                if (typeof payload === 'number' && !retained) {
                    const state = states.get(path);
                    target(node.id, { seek: payload, ...(['OCCURRING', 'PAUSED'].includes(state) && {
                        state, media: media(path, ''), playhead: payload, occurrence: occurrences.get(path) ?? 0,
                    }) }, topic);
                }
            } else target(node.id, { properties: { [anchor]: payload } }, topic);
            if (flags.get(path)) focus(path, topic);
            return;
        }
        if (event === 'presentationEvent' && leaf === 'state' && !anchor) {
            const state = typeof payload === 'string' ? payload.toUpperCase() : null;
            states.set(path, state);
            if (retained && node.type === 'media' && !node.device && ['OCCURRING', 'PAUSED'].includes(state)) {
                target(node.id, { state, media: media(path, ''), catchUp: true }, topic);
            }
            return;
        }
        if (event === 'presentationEvent' && leaf === 'occurrences' && !anchor) {
            if (Number.isInteger(payload)) occurrences.set(path, payload);
            else if (payload === null) occurrences.delete(path);
            return;
        }
        // A node on a remote device is presented there, not by the Player (A.3.20.4).
        if (node.type !== 'media' || node.device) return;
        if (event === 'preparationEvent' && leaf === 'prepared' && payload === false) {
            target(node.id, { prepared: null }, topic);
            return;
        }
        if (leaf !== 'actionNotification' || !payload || !['presentationEvent', 'preparationEvent'].includes(event)) return;
        if (event === 'preparationEvent') {
            if (payload.action === 'start') target(node.id, { prepared: media(path, anchor, payload.from) }, topic);
            if (payload.action === 'pause' || payload.action === 'resume') target(node.id, { preparationPaused: payload.action === 'pause' }, topic);
            return;
        }
        switch (payload.action) {
            case 'start': target(node.id, { state: 'OCCURRING', media: media(path, anchor, payload.from), restart: true,
                occurrence: occurrences.get(path) ?? 0, ...(payload.from > 0 && { playhead: payload.from }) }, topic); break;
            case 'stop': target(node.id, { state: payload.freeze ? 'FROZEN' : 'SLEEPING' }, topic); break;
            case 'abort': target(node.id, { state: 'SLEEPING' }, topic); break;
            case 'pause': target(node.id, { state: 'PAUSED' }, topic); break;
            case 'resume': target(node.id, { state: 'OCCURRING' }, topic); break;
        }
    }
    return {
        receive: input,
        pathFor: (id) => [...nodes].find(([, n]) => n.id === id)?.[0] ?? id,
        reset() { awaitingNodes.clear(); nodes.clear(); values.clear(); occurrences.clear(); states.clear(); flags.clear(); interfaces.clear(); },
    };
}
