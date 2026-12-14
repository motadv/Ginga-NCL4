import { applyProperties, missingProperties } from './presentation-properties.js';
import { drawHighlight, missingBorder } from './highlight.js';

export function createScene({ renderers, surface, report, now = Date.now }) {
    const records = new Map();
    const unrenderable = new Set();
    const focuses = new Map();

    function log(type, msg, topic) { report({ kind: 'log', type, msg, topic }); }

    function record(path) {
        let r = records.get(path);
        if (!r) {
            r = { renderer: null, mime: null, properties: {}, state: 'SLEEPING', prepared: null, alt: null };
            records.set(path, r);
        }
        return r;
    }

    function build(path, media) {
        const create = renderers[media.mime];
        if (!create) {
            if (!unrenderable.has(media.mime)) {
                unrenderable.add(media.mime);
                log('info', `Tipo sem renderizador: ${media.mime}`);
            }
            return nullRenderer();
        }
        const renderer = create(media, {
            onEnd: () => {
                const rec = records.get(path);
                if (rec?.renderer !== renderer || !['OCCURRING', 'PAUSED'].includes(rec.state)) return;
                reconcile(path, { state: rec.properties.freeze === true ? 'FROZEN' : 'SLEEPING' });
                report({ kind: 'onEnd', path });
            },
            onMedia: (event, currentTime, shownAt) => mediaEvent(path, renderer, event, currentTime, shownAt),
            log,
        });
        return renderer;
    }

    function prepare(path, rec, media) {
        const renderer = build(path, media);
        if (media.from > 0 && renderer.playhead) renderer.seek(media.from);
        const preparation = rec.prepared = newPreparation(renderer, media);
        renderer.ready().then(() => reportStops(path, preparation), (error) => loadFailed(path, preparation, error));
    }

    function claimPreparationEnd(path, preparation) {
        const now = records.get(path);
        if (preparation.ended) return false;
        if (now?.prepared !== preparation && now?.renderer !== preparation.renderer) return false;
        preparation.ended = true;
        return true;
    }

    function reportStops(path, preparation) {
        if (preparation.paused) {
            preparation.heldStops = true;
            return;
        }
        if (!claimPreparationEnd(path, preparation)) return;
        log('info', `Mídia preparada: ${path}`);
        report({ kind: 'preparation', path, transition: 'stops' });
    }

    function loadFailed(path, preparation, error) {
        if (!claimPreparationEnd(path, preparation)) return;
        log('error', `Falha ao carregar ${path}: ${error?.message ?? error}`);
        report({ kind: 'preparation', path, transition: 'aborts' });
        const rec = records.get(path);
        if (rec.prepared === preparation) dropPreparation(rec);
        if (rec.renderer === preparation.renderer) {
            withdraw(path, rec);
            report({ kind: 'scene-change' });
        }
        if (!rec.renderer && !rec.prepared) records.delete(path);
    }

    function dropPreparation(rec) {
        rec.prepared?.renderer.detach();
        rec.prepared = null;
    }

    function withdraw(path, rec) {
        if (!rec.renderer) return;
        dropAlternative(rec);
        rec.renderer.detach();
        rec.renderer = null;
        rec.state = 'SLEEPING';
        log('info', `Mídia removida: ${path}`);
    }

    function present(path, rec, media, { catchUp = false } = {}) {
        const kept = !!rec.renderer && sameContent(rec, media);
        let renderer = rec.renderer;
        const p = rec.prepared;
        rec.loadingPreparation = null;
        const begin = p && samePreparation(p.media, media) ? p.media.from ?? 0
            : kept && rec.keptPreparation && samePreparation(rec.keptPreparation, media) ? rec.keptPreparation.from : 0;
        rec.keptPreparation = { mime: media.mime, src: media.src, anchor: media.anchor, from: begin };
        if (kept) {
            dropPreparation(rec);
            rec.state = 'SLEEPING';
            log('info', `Mídia reiniciada: ${path}`);
        } else {
            withdraw(path, rec);
            if (p && samePreparation(p.media, media)) {
                renderer = p.renderer;
                rec.prepared = null;
                if (p.hidden) renderer.content.style.display = '';
                if (!p.ended) {
                    rec.loadingPreparation = p;
                    renderer.playable().then(() => reportStops(path, p), (error) => loadFailed(path, p, error));
                }
            } else {
                dropPreparation(rec);
                renderer = build(path, media);
                const loading = newPreparation(renderer, media);
                if (catchUp) renderer.playable().catch((error) => log('error', `Falha ao carregar ${path}: ${error?.message ?? error}`));
                else renderer.playable().catch((error) => loadFailed(path, loading, error));
            }
        }
        rec.renderer = renderer;
        rec.released = false;
        Object.assign(rec, { displayed: false, awaits: null, stalled: false });
        rec.mime = media.mime;
        rec.src = media.src;
        // Retained state can arrive before all retained property topics; they follow in the same burst.
        const missing = catchUp ? [] : missingProperties(media.properties);
        if (missing.length) log('error', `Erro de contrato: ${path} sem ${missing.join(', ')}`);
        rec.properties = { ...media.properties };
        applyProperties(renderer.content, rec.properties, renderer.text);
        applyProperties(rec.alt?.renderer.content, rec.properties, rec.alt?.renderer.text);
        if (renderer.content && !kept && !(p?.hidden && renderer === p.renderer)) surface.attach(renderer.content);
        if (renderer.content && focuses.has(path)) drawFocus(path);
        return kept;
    }

    function keepPrepared(path, rec) {
        const { renderer } = rec;
        if (!renderer || rec.prepared || rec.released || renderer.notKeptPrepared) return withdraw(path, rec);
        dropAlternative(rec);
        drawHighlight(renderer.content, null);
        renderer.pause();
        if (renderer.playhead) renderer.seek(rec.keptPreparation.from);
        if (renderer.content) renderer.content.style.display = 'none';
        const loading = rec.loadingPreparation;
        rec.prepared = loading?.renderer === renderer && !loading.ended ? loading
            : { ...newPreparation(renderer, rec.keptPreparation), ended: true };
        rec.prepared.hidden = !!renderer.content;
        Object.assign(rec, { renderer: null, state: 'SLEEPING', loadingPreparation: null });
        log('info', `Mídia parada, mantida preparada: ${path}`);
    }

    function sameContent(a, b) {
        return a.mime === b.mime && a.src === b.src;
    }

    function samePreparation(prepared, media) {
        return sameContent(prepared, media) && (prepared.anchor ?? '') === (media.anchor ?? '');
    }

    function shown(rec) {
        return rec.alt?.renderer.content ?? rec.renderer?.content;
    }

    function showAlternative(path, rec, src) {
        const renderer = build(path, { mime: rec.mime, src });
        if (!renderer.content) {
            renderer.detach();
            return;
        }
        applyProperties(renderer.content, rec.properties, renderer.text);
        surface.attach(renderer.content);
        if (rec.state === 'OCCURRING') renderer.play();
        rec.renderer.content.style.display = 'none';
        rec.alt = { src, renderer };
    }

    function dropAlternative(rec) {
        if (!rec.alt) return;
        rec.alt.renderer.detach();
        rec.alt = null;
        if (rec.renderer?.content) rec.renderer.content.style.display = '';
    }

    function drawFocus(path) {
        const focus = focuses.get(path);
        const rec = records.get(path);
        if (!rec?.renderer?.content) return;
        if (focus.src && !rec.alt) showAlternative(path, rec, focus.src);
        drawHighlight(shown(rec), focus);
    }

    function refocus(next, path = next?.path) {
        if (!path) {
            for (const path of [...focuses.keys()]) refocus(null, path);
            return;
        }
        const previous = focuses.get(path);
        const previousRecord = records.get(path);
        const missing = next ? missingBorder(next) : [];
        if (missing.length) log('error', `Erro de contrato: Foco em ${path} sem ${missing.join(', ')}`);
        if (previousRecord) {
            drawHighlight(shown(previousRecord), null);
            if (previous?.src !== next?.src || !next) dropAlternative(previousRecord);
        }
        if (next) focuses.set(path, { ...next }); else focuses.delete(path);
        if (next) drawFocus(path);
        report({ kind: 'scene-change' });
    }

    function watchDisplay(path, rec, occurrence, seek) {
        const { renderer, loadingPreparation } = rec;
        const presentation = rec.presentation = { occurrence };
        renderer.displayed().then(({ currentTime, shownAt } = {}) => {
            if (records.get(path) !== rec || rec.renderer !== renderer || rec.presentation !== presentation) return;
            if (loadingPreparation) reportStops(path, loadingPreparation);
            rec.displayed = true;
            if (typeof occurrence !== 'number') return;
            if (typeof seek === 'number' && rec.state !== 'OCCURRING') return;
            report({ kind: typeof seek === 'number' ? 'seeked' : 'displayBegan', path, occurrence, ...(typeof currentTime === 'number' && { currentTime }), shownAt: shownAt ?? now() });
        }, () => {});
    }

    function mediaEvent(path, renderer, event, currentTime, shownAt) {
        const rec = records.get(path);
        if (rec?.renderer !== renderer || !rec.displayed || rec.state !== 'OCCURRING') return;
        let kind = null;
        if (event === 'seeked' && rec.awaits === 'seeked') kind = 'seeked';
        else if (event === 'playing' && rec.awaits === 'resumed') kind = 'resumed';
        else if (event === 'playing' && !rec.awaits && rec.stalled) kind = 'playing';
        else if (event === 'waiting' && !rec.awaits && !rec.stalled) kind = 'stalled';
        if (!kind) return;
        if (kind !== 'stalled') rec.awaits = null;
        rec.stalled = kind === 'stalled';
        report({ kind, path, occurrence: rec.presentation?.occurrence, currentTime, shownAt: shownAt ?? now() });
    }

    function awaitShown(rec, awaits) {
        if (!rec.displayed) return;
        rec.awaits = awaits;
        rec.stalled = false;
    }

    function setPreparationPaused(path, rec, paused) {
        const preparation = rec.prepared ?? rec.loadingPreparation;
        if (!preparation || preparation.ended) return;
        preparation.paused = paused;
        if (!paused && preparation.heldStops) reportStops(path, preparation);
    }

    function reconcile(path, target) {
        // Timed media wait for their next start or seek so a late join never plays from the wrong position.
        if (target.catchUp && target.media && (!renderers[target.media.mime] || renderers[target.media.mime].timed)) return;
        const rec = record(path);
        let changed = false;
        let built = false;

        if ('prepared' in target) {
            rec.released = target.prepared === null;
            dropPreparation(rec);
            if (target.prepared) prepare(path, rec, target.prepared);
        }

        if ('preparationPaused' in target) setPreparationPaused(path, rec, target.preparationPaused);

        if (target.state === 'SLEEPING') {
            changed = !!rec.renderer;
            keepPrepared(path, rec);
        } else if (target.state) {
            const onStage = !!rec.renderer;
            const builds = target.media && (target.restart || !onStage);
            if (builds) {
                built = true;
                const kept = present(path, rec, target.media, { catchUp: target.catchUp });
                const playhead = target.playhead ?? (kept ? 0 : undefined);
                for (const r of [rec.renderer, rec.alt?.renderer].filter((r) => r?.playhead)) {
                    if (typeof playhead === 'number') r.seek(playhead);
                }
                watchDisplay(path, rec, target.occurrence, target.seek);
            }
            if (rec.renderer && rec.state !== target.state) {
                if (!builds && rec.state === 'PAUSED' && target.state === 'OCCURRING') awaitShown(rec, 'resumed');
                else if (target.state !== 'OCCURRING') awaitShown(rec, null);
                for (const r of [rec.renderer, rec.alt?.renderer].filter(Boolean)) {
                    if (target.state === 'OCCURRING') r.play();
                    else r.pause();
                }
                rec.state = target.state;
                log('info', `Mídia ${STATE_LOG[target.state]}: ${path}`);
                changed = true;
            }
        }

        if (rec.renderer && target.properties) {
            Object.assign(rec.properties, target.properties);
            applyProperties(rec.renderer.content, target.properties, rec.renderer.text);
            applyProperties(rec.alt?.renderer.content, target.properties, rec.alt?.renderer.text);
            log('info', `Propriedades ${JSON.stringify(target.properties)}: ${path}`);
            changed = true;
        }

        if (!built && rec.renderer && typeof target.seek === 'number') {
            if (rec.state === 'OCCURRING') awaitShown(rec, 'seeked');
            rec.renderer.seek(target.seek);
            log('info', `Mídia posicionada em ${target.seek}s: ${path}`);
        }

        if (!rec.renderer && !rec.prepared) records.delete(path);
        if (changed) report({ kind: 'scene-change' });
    }

    function receive(message) {
        switch (message.kind) {
            case 'target':
                reconcile(message.path, message.target);
                break;
            case 'canvas': {
                const renderer = records.get(message.path)?.renderer;
                if (!renderer?.draw) break;
                log('cmd-canvas', `[CANVAS ${message.batch.ops.length}] ${message.path}`, message.topic);
                renderer.draw(message.batch);
                report({ kind: 'scene-change' });
                break;
            }
            case 'canvas-read': {
                const { path, read } = message;
                const renderer = records.get(path)?.renderer;
                log('cmd-canvas', `[CANVAS ${read.op}] ${path}`, message.topic);
                const answered = renderer?.read ? renderer.read(read) : Promise.resolve({ error: `${path} is not on the stage` });
                answered.then((answer) => report({ kind: 'canvas-answer', path, id: read.id, answer }));
                break;
            }
            case 'focus':
                log('cmd-focus', message.focus ? `[FOCUS ${message.focus.state}] ${message.focus.path}` : '[FOCUS] nenhum', message.topic);
                refocus(message.focus, message.path);
                break;
            case 'appSwap':
                for (const path of [...records.keys()]) {
                    reconcile(path, { state: 'SLEEPING' });
                    reconcile(path, { prepared: null });
                }
                focuses.clear();
                break;
        }
    }

    function view() {
        return [...records.entries()]
            .filter(([, r]) => r.renderer?.content)
            .map(([path, r]) => ({
                path,
                mime: r.mime,
                state: r.state,
                properties: { ...r.properties },
                focus: focuses.get(path)?.state ?? null,
                playhead: r.renderer.playhead?.() ?? null,
            }));
    }

    return { receive, view };
}

function newPreparation(renderer, media) {
    return { renderer, media, ended: false, paused: false, heldStops: false };
}

const STATE_LOG = { OCCURRING: 'em apresentação', PAUSED: 'pausada', FROZEN: 'congelada' };

function nullRenderer() {
    return {
        content: null,
        ready: () => Promise.resolve(),
        playable: () => Promise.resolve(),
        displayed: () => Promise.resolve({}),
        play() {},
        pause() {},
        seek() {},
        detach() {},
    };
}
