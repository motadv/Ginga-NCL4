import { mediaURL } from './config.js';
import { createCanvases } from './canvas.js';
import { declaredFaces, familyOf, fontsLoaded } from './fonts.js';

const timedRenderer = (tag, label) => Object.assign((media, hooks) => timed(tag, label, media, hooks), { timed: true });
const video = timedRenderer('video', 'Vídeo');
const audio = timedRenderer('audio', 'Áudio');

export const domRenderers = {
    'text/html': html,
    'text/plain': text,
    'image/png': image,
    'image/jpeg': image,
    'image/gif': image,
    'image/svg+xml': image,
    'image/webp': image,
    'image/bmp': image,
    'audio/mpeg': audio,
    'audio/mp4': audio,
    'audio/aac': audio,
    'audio/ogg': audio,
    'audio/wav': audio,
    'audio/x-wav': audio,
    'audio/flac': audio,
    'audio/webm': audio,
    'video/mp4': video,
    'video/webm': video,
    'video/ogg': video,
    'application/x-ginga-NCLua': nclua,
    'application/x-ncl-NCLua': nclua,
};

export function domSurface(stage) {
    return { attach: (content) => stage.appendChild(content) };
}

function content(tag, media) {
    const el = document.createElement(tag);
    el.id = media.path;
    el.classList.add('ncl-media');
    return el;
}

function timed(tag, label, media, { onEnd, onMedia, log }) {
    const el = content(tag, media);
    el.src = mediaURL(media.src);
    el.preload = 'auto';
    el.controls = false;
    el.removeAttribute('controls');
    el.onended = () => {
        log('event-out', `${label} terminou: ${media.path}`);
        onEnd();
    };
    el.onplay = () => log('event-out', `${label} iniciou: ${media.path}`);
    for (const event of ['seeked', 'playing', 'waiting']) {
        el.addEventListener(event, () => onMedia?.(event, el.currentTime));
    }
    el.addEventListener('stalled', () => {
        if (el.readyState < el.HAVE_FUTURE_DATA) onMedia?.('waiting', el.currentTime);
    });
    const pace = el.requestVideoFrameCallback ? watchPace(el, (...shown) => onMedia?.(...shown)) : null;
    return {
        content: el,
        ready: () => buffered(el, el.HAVE_ENOUGH_DATA, 'canplaythrough'),
        playable: () => buffered(el, el.HAVE_FUTURE_DATA, 'canplay'),
        play: () => Promise.resolve(el.play()).catch(() => {}),
        pause: () => el.pause(),
        seek: (time) => { el.currentTime = time; },
        playhead: () => el.currentTime,
        displayed: () => firstFrame(el).then((shown) => {
            if (typeof shown.currentTime === 'number') pace?.timeFrom(shown);
            return shown;
        }),
        detach: () => { pace?.stop(); el.pause(); el.remove(); },
    };
}

function buffered(el, readyState, event) {
    return new Promise((resolve, reject) => {
        if (el.readyState >= readyState) return resolve();
        if (el.error) return reject(mediaError(el));
        el.addEventListener(event, resolve, { once: true });
        el.addEventListener('error', () => reject(mediaError(el)), { once: true });
    });
}

function mediaError(el) {
    return new Error(el.error?.message || `MediaError ${el.error?.code ?? ''}`.trim());
}

const displayClock = {
    now: () => Date.now(),
    fromPerformance: (t) => performance.timeOrigin + t,
    afterPaint: (cb) => requestAnimationFrame(() => setTimeout(cb, 0)),
    at: (t, cb) => setTimeout(cb, Math.max(0, t - Date.now())),
};

const steadySpan = 0.1;
const rateTolerance = 0.2;

function spanStart(frames, last) {
    return frames.findLast((f) => last.mediaTime - f.mediaTime >= steadySpan);
}

function atNormalRate(start, last) {
    const media = (last.mediaTime - start.mediaTime) * 1000;
    const display = last.expectedDisplayTime - start.expectedDisplayTime;
    return Math.abs(display - media) <= rateTolerance * media;
}

function atOneX(frames, frame) {
    frames.push(frame);
    const start = spanStart(frames, frame);
    if (!start) return false;
    frames.splice(0, frames.indexOf(start));
    return atNormalRate(start, frame);
}

function onScreen(clock, frame) {
    return Math.round(clock.fromPerformance(frame.expectedDisplayTime));
}

export function firstFrame(el, clock = displayClock) {
    return new Promise((resolve, reject) => {
        const failed = () => reject(mediaError(el));
        if (el.error) return failed();
        el.addEventListener('error', failed, { once: true });
        if (el.requestVideoFrameCallback) {
            let still;
            const moving = [];
            const painted = (_, frame) => {
                still ??= frame.mediaTime;
                if (frame.mediaTime !== still && atOneX(moving, frame)) {
                    const shownAt = onScreen(clock, frame);
                    clock.at(shownAt, () => resolve({ currentTime: frame.mediaTime, shownAt }));
                    return;
                }
                el.requestVideoFrameCallback(painted);
            };
            el.requestVideoFrameCallback(painted);
        } else {
            el.addEventListener('playing', () => resolve({ currentTime: el.currentTime, shownAt: clock.now() }), { once: true });
        }
    });
}

const lagTolerance = 0.1;

export function watchPace(el, emit, clock = displayClock) {
    let reference = null;
    let stalled = false;
    let frames = [];
    let pending = null;
    let stopped = false;
    const reset = () => { reference = null; stalled = false; frames = []; pending = null; };
    const painted = (_, frame) => {
        if (stopped) return;
        el.requestVideoFrameCallback(painted);
        if (el.paused || pending) return;
        if (reference && !stalled) {
            const lag = (onScreen(clock, frame) - reference.shownAt) / 1000 - (frame.mediaTime - reference.currentTime);
            if (lag <= lagTolerance) return;
            stalled = true;
            frames = [];
            emit('waiting', frame.mediaTime);
        }
        if (!atOneX(frames, frame)) return;
        const shown = { currentTime: frame.mediaTime, shownAt: onScreen(clock, frame) };
        if (!stalled) {
            reference = shown;
            frames = [];
            return;
        }
        const back = pending = {};
        clock.at(shown.shownAt, () => {
            if (pending !== back) return;
            reset();
            reference = shown;
            emit('playing', shown.currentTime, shown.shownAt);
        });
    };
    el.requestVideoFrameCallback(painted);
    for (const event of ['seeking', 'seeked', 'pause', 'play', 'playing', 'waiting']) el.addEventListener(event, reset);
    return {
        timeFrom: (shown) => { reset(); reference = shown; },
        stop: () => { stopped = true; },
    };
}

export function loadedAndPainted(el, clock = displayClock) {
    return new Promise((resolve, reject) => {
        const painted = () => clock.afterPaint(() => resolve({ shownAt: clock.now() }));
        if (el.complete) return painted();
        el.addEventListener('load', painted, { once: true });
        el.addEventListener('error', () => reject(loadError(el)), { once: true });
    });
}

function loadError(el) {
    return new Error(`não carregou ${el.src}`);
}

function paintedAfter(loaded) {
    return () => loaded.then(() => new Promise((resolve) => displayClock.afterPaint(() => resolve({ shownAt: displayClock.now() }))));
}

function image(media, { log }) {
    const el = content('img', media);
    const loaded = new Promise((resolve, reject) => {
        el.addEventListener('load', resolve, { once: true });
        el.addEventListener('error', () => reject(loadError(el)), { once: true });
    });
    el.src = mediaURL(media.src);
    el.onload = () => log('event-out', `Imagem carregada: ${media.path}`);
    return untimed(el, loaded, () => loadedAndPainted(el));
}

function text(media) {
    const el = content('div', media);
    const shadow = el.attachShadow({ mode: 'open' });
    const sheet = document.createElement('link');
    sheet.rel = 'stylesheet';
    const body = document.createElement('div');
    shadow.append(sheet, body);
    const loaded = fetch(mediaURL(media.src), { cache: 'no-store' })
        .then((res) => (res.ok ? res.text() : Promise.reject(new Error(`HTTP ${res.status}`))))
        .then((txt) => { body.textContent = txt.trim(); });
    const styled = textTarget(drawInto(body, sheet));
    styled.attach();
    return { ...untimed(el, loaded, paintedAfter(loaded)), text: styled };
}

function drawInto(root, link) {
    return ({ fonts, href }) => {
        Object.assign(root.style, fonts);
        if (href) link.setAttribute('href', href);
        else link.removeAttribute('href');
    };
}

const GENERIC_FAMILIES = ['serif', 'sans-serif', 'monospace', 'cursive', 'fantasy', 'system-ui'];

const cssFamily = (family) => (GENERIC_FAMILIES.includes(family) ? family : JSON.stringify(family));

// textTarget holds a text media's fonts and sheet until its document can take them, so a set before load is kept.
export function textTarget(draw) {
    const fonts = {};
    let href = '';
    let attached = false;
    const redraw = () => { if (attached) draw({ fonts: { ...fonts }, href }); };
    return {
        set(name, value) {
            fonts[name] = value;
            redraw();
        },
        family(families) {
            this.set('fontFamily', [...families.map(familyOf), 'Noto Sans'].map(cssFamily).join(', '));
        },
        sheet(src) {
            href = src ? mediaURL(src) : '';
            redraw();
        },
        attach() {
            attached = true;
            redraw();
        },
    };
}

// A page runs sandboxed from the Player's origin, so the Player styles it only through this listener (#350).
const PAGE_STYLER = `<script>(() => {
  const sheet = document.createElement('link');
  sheet.rel = 'stylesheet';
  const faces = document.createElement('style');
  addEventListener('message', (e) => {
    if (e.source !== parent || !e.data || e.data.ncl !== 'text') return;
    const { fonts, href, declared } = e.data;
    document.head.append(faces, sheet);
    faces.textContent = declared.map((f) => '@font-face{font-family:' + JSON.stringify(f.family) + ';src:url(' + JSON.stringify(f.src) + ');font-style:' + f.style + ';font-weight:' + f.weight + '}').join('');
    if (href) sheet.setAttribute('href', href); else sheet.removeAttribute('href');
    Object.assign(document.documentElement.style, fonts);
  });
})();</script>`;

// framedPage keeps the page's own links resolving to the bundle and puts the styler ahead of its content, after any doctype.
export function framedPage(page, url) {
    const doctype = page.match(/^\s*<!doctype[^>]*>/i)?.[0] ?? '';
    return `${doctype}<base href="${url.replace(/"/g, '&quot;')}">${PAGE_STYLER}${page.slice(doctype.length)}`;
}

function html(media, { log }) {
    const el = content('iframe', media);
    el.setAttribute('sandbox', 'allow-scripts');
    el.style.border = 'none';
    const url = mediaURL(media.src);
    el.dataset.src = url;
    const styled = textTarget((drawn) => el.contentWindow?.postMessage({ ncl: 'text', ...drawn, declared: declaredFaces() }, '*'));
    const loaded = fetch(url, { cache: 'no-store' })
        .then((res) => (res.ok ? res.text() : Promise.reject(new Error(`HTTP ${res.status}`))))
        .then((page) => new Promise((resolve) => {
            el.addEventListener('load', resolve, { once: true });
            el.srcdoc = framedPage(page, url);
        }))
        .then(() => styled.attach());
    loaded.then(() => log('event-out', `Página carregada: ${media.path}`), () => {});
    return { ...untimed(el, loaded, paintedAfter(loaded)), notKeptPrepared: true, text: styled };
}

function nclua(media) {
    const box = document.createElement('div');
    box.id = media.path;
    Object.assign(box.style, { position: 'absolute', overflow: 'hidden' });
    const canvases = createCanvases((width, height) => Object.assign(document.createElement('canvas'), { width, height }), { loadImage, dump });
    const drawn = Promise.resolve();
    let queue = Promise.resolve();
    const inOrder = (work) => (queue = queue.then(fontsLoaded).then(work));
    return {
        ...untimed(box, drawn, paintedAfter(drawn)),
        notKeptPrepared: true,
        draw(batch) {
            inOrder(() => {
                const shown = canvases.draw(batch);
                if (shown.parentNode === box) return;
                Object.assign(shown.style, { position: 'absolute', left: '0', top: '0', width: `${shown.width}px`, height: `${shown.height}px` });
                box.appendChild(shown);
                box.classList.add('ncl-media');
            });
        },
        read: (request) => inOrder(() => canvases.read(request)),
    };
}

const dumped = new Map();

async function loadImage(src) {
    const img = new Image();
    // The bundle host is another origin; without CORS the canvas would be tainted and unreadable.
    img.crossOrigin = 'anonymous';
    img.src = dumped.get(src) ?? mediaURL(src);
    await img.decode();
    return img;
}

async function dump(el, path, format, quality, force) {
    if (dumped.has(path) && !force) throw new Error('file already exists');
    const blob = await new Promise((resolve) => el.toBlob(resolve, `image/${format}`, quality));
    if (!blob) throw new Error('image encoding error');
    if (dumped.has(path)) URL.revokeObjectURL(dumped.get(path));
    dumped.set(path, URL.createObjectURL(blob));
}

function untimed(el, loaded, displayed) {
    loaded.catch(() => {});
    return {
        content: el,
        ready: () => loaded,
        playable: () => loaded,
        displayed,
        play() {},
        pause() {},
        seek() {},
        detach: () => el.remove(),
    };
}
