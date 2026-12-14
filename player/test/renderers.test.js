import { test } from 'node:test';
import assert from 'node:assert/strict';

import { domRenderers, firstFrame, watchPace, loadedAndPainted, textTarget, framedPage } from '../src/renderers.js';
import { createScene } from '../src/scene.js';

const rendered = [
    'text/html', 'text/plain',
    'image/png', 'image/jpeg', 'image/gif', 'image/svg+xml', 'image/webp',
    'audio/mpeg', 'audio/ogg', 'audio/wav', 'audio/mp4', 'audio/aac', 'audio/flac',
    'video/mp4', 'video/webm', 'video/ogg',
];

test('the renderer table has a renderer for each MIME type the Engine infers for common media', () => {
    for (const mime of rendered) assert.equal(typeof domRenderers[mime], 'function', mime);
});

test('the renderer table is keyed by MIME type alone, never by extension or media kind', () => {
    for (const key of Object.keys(domRenderers)) assert.match(key, /^[a-z]+\/[\w.+-]+$/, key);
});

test('the renderer table leaves nested NCL and the settings node to the null renderer', () => {
    for (const mime of ['application/x-ginga-NCL', 'application/x-ginga-settings', 'application/octet-stream']) {
        assert.equal(domRenderers[mime], undefined, mime);
    }
});

test('both NCLua types have the Canvas renderer (ADR nclua)', () => {
    assert.equal(typeof domRenderers['application/x-ginga-NCLua'], 'function');
    assert.equal(domRenderers['application/x-ncl-NCLua'], domRenderers['application/x-ginga-NCLua']);
});

test('the renderer table marks audio and video as timed and leaves discrete media untimed', () => {
    for (const [mime, renderer] of Object.entries(domRenderers)) {
        assert.equal(Boolean(renderer.timed), mime.startsWith('audio/') || mime.startsWith('video/'), mime);
    }
});

function fakeElement({ frames = false, complete = false } = {}) {
    const el = new EventTarget();
    el.complete = complete;
    el.error = null;
    el.currentTime = 1.5;
    if (frames) el.requestVideoFrameCallback = (cb) => { el.paintFrame = (meta) => { el.paintFrame = null; cb(0, meta); }; };
    return el;
}

const fakeClock = { now: () => 1000, fromPerformance: (t) => 500 + t, afterPaint: (cb) => cb(), at: (_, cb) => cb() };

function paintAll(el, frames) {
    for (const [mediaTime, expectedDisplayTime] of frames) el.paintFrame?.({ mediaTime, expectedDisplayTime });
}

test('a video displays from the first frame at which its clock runs at 1×, at that frame\'s media time', async () => {
    const el = fakeElement({ frames: true });
    const shown = firstFrame(el, fakeClock);
    paintAll(el, [[0, 0], [0.04, 100], [0.08, 180], [0.12, 260], [0.16, 300], [0.2, 340], [0.24, 380], [0.28, 420]]);
    assert.deepEqual(await shown, { currentTime: 0.24, shownAt: 880 });
});

test('a video at 1× on a refresh its frame rate does not divide displays within its first frames', async () => {
    const el = fakeElement({ frames: true });
    const shown = firstFrame(el, fakeClock);
    const refresh = 1000 / 60;
    paintAll(el, [[0, 0], ...[1, 2, 3, 4, 5, 6].map((k) => [k * 0.04, Math.ceil((k * 40) / refresh) * refresh])]);
    assert.deepEqual(await shown, { currentTime: 0.16, shownAt: 667 });
});

test('a still frame painted before the video plays does not begin its display', async () => {
    const el = fakeElement({ frames: true });
    let shown = null;
    firstFrame(el, fakeClock).then((s) => { shown = s; });
    paintAll(el, [[0, 10], [0, 20], [0, 300]]);
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.equal(shown, null);
    paintAll(el, [[0.04, 340], [0.08, 380], [0.12, 420], [0.16, 460]]);
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.deepEqual(shown, { currentTime: 0.16, shownAt: 960 });
});

test('a frame painted later than its callback is reported once it is on screen', async () => {
    const el = fakeElement({ frames: true });
    const waits = [];
    const clock = { ...fakeClock, at: (t, cb) => { waits.push(t); cb(); } };
    const shown = firstFrame(el, clock);
    paintAll(el, [[0, 0], [0.04, 40], [0.08, 80], [0.12, 120], [0.16, 160]]);
    assert.deepEqual(await shown, { currentTime: 0.16, shownAt: 660 });
    assert.deepEqual(waits, [660], 'it waits for the frame\'s display time');
});

test('a timed element without frame callbacks displays when it starts playing', async () => {
    const el = fakeElement();
    const shown = firstFrame(el, fakeClock);
    el.dispatchEvent(new Event('playing'));
    assert.deepEqual(await shown, { currentTime: 1.5, shownAt: 1000 });
});

test('a timed element that fails to load never displays', async () => {
    const el = fakeElement({ frames: true });
    const shown = firstFrame(el, fakeClock);
    el.dispatchEvent(new Event('error'));
    await assert.rejects(shown);

    el.error = { code: 4 };
    await assert.rejects(firstFrame(el, fakeClock), 'an error before the START too');
});

test('an image displays once loaded and painted, and never on a load error', async () => {
    const el = fakeElement();
    const shown = loadedAndPainted(el, fakeClock);
    el.dispatchEvent(new Event('load'));
    assert.deepEqual(await shown, { shownAt: 1000 });

    const broken = fakeElement();
    const failed = loadedAndPainted(broken, fakeClock);
    broken.dispatchEvent(new Event('error'));
    await assert.rejects(failed);

    assert.deepEqual(await loadedAndPainted(fakeElement({ complete: true }), fakeClock), { shownAt: 1000 });
});

function stubDOM() {
    const created = [];
    globalThis.document = {
        createElement(tag) {
            const el = new EventTarget();
            Object.assign(el, {
                tag, style: {}, classList: { add() {} }, complete: false, error: null, readyState: 0,
                HAVE_FUTURE_DATA: 3, HAVE_ENOUGH_DATA: 4,
                removeAttribute() {}, setAttribute() {}, pause() {}, remove() {},
                attachShadow: () => ({ append() {} }),
                play: () => Promise.resolve(),
            });
            created.push(el);
            return el;
        },
    };
    let status = 200;
    globalThis.fetch = async () => ({ ok: status === 200, status, text: async () => 'Olá' });
    return { created, respond: (s) => { status = s; } };
}

function sceneOnDOM() {
    const reports = [];
    const scene = createScene({
        renderers: domRenderers,
        surface: { attach() {} },
        report: (e) => { if (e.kind !== 'log' && e.kind !== 'scene-change') reports.push(e); },
    });
    return { scene, reports };
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

for (const [kind, mime] of [['an image', 'image/png'], ['a video', 'video/mp4']]) {
    test(`${kind} whose content fails to load reports its preparation aborts, never stops`, async () => {
        const dom = stubDOM();
        const { scene, reports } = sceneOnDOM();
        scene.receive({ kind: 'target', path: 'm', target: { prepared: { path: 'm', mime, src: 'missing' } } });
        dom.created[0].dispatchEvent(new Event('error'));
        await settle();
        assert.deepEqual(reports, [{ kind: 'preparation', path: 'm', transition: 'aborts' }]);
    });
}

test('a text whose content fails to load reports its preparation aborts, never stops', async () => {
    const dom = stubDOM();
    dom.respond(404);
    const { scene, reports } = sceneOnDOM();
    scene.receive({ kind: 'target', path: 't', target: { prepared: { path: 't', mime: 'text/plain', src: 'missing.txt' } } });
    await settle();
    assert.deepEqual(reports, [{ kind: 'preparation', path: 't', transition: 'aborts' }]);
});

test('an image and a text that load report their preparation stops', async () => {
    const dom = stubDOM();
    const { scene, reports } = sceneOnDOM();
    scene.receive({ kind: 'target', path: 'm', target: { prepared: { path: 'm', mime: 'image/png', src: 'red.png' } } });
    scene.receive({ kind: 'target', path: 't', target: { prepared: { path: 't', mime: 'text/plain', src: 'ola.txt' } } });
    dom.created[0].dispatchEvent(new Event('load'));
    await settle();
    assert.deepEqual(reports.map((e) => [e.path, e.transition]).sort(), [['m', 'stops'], ['t', 'stops']]);
});

function pacedVideo() {
    const el = fakeElement({ frames: true });
    el.paused = false;
    const sent = [];
    const pace = watchPace(el, (event, currentTime, shownAt) => sent.push([event, currentTime, shownAt]), fakeClock);
    pace.timeFrom({ currentTime: 0.16, shownAt: 660 });
    return { el, sent };
}

test('a video whose frames freeze after its display began sends waiting, then playing at its first frame back at 1×', () => {
    const { el, sent } = pacedVideo();
    paintAll(el, [[0.2, 200], [0.24, 240], [0.28, 580], [0.28, 600], [0.32, 620], [0.36, 660], [0.4, 700]]);
    assert.deepEqual(sent, [['waiting', 0.28, undefined], ['playing', 0.4, 1200]]);
});

test('a video at half speed sends waiting once 100 ms behind 1×; one within 100 ms sends nothing', () => {
    const slow = pacedVideo();
    paintAll(slow.el, [[0.18, 200], [0.2, 240], [0.22, 280], [0.24, 320], [0.26, 360], [0.28, 400]]);
    assert.deepEqual(slow.sent, [['waiting', 0.28, undefined]], '120 ms behind at 0.28 s');

    const close = pacedVideo();
    paintAll(close.el, [[0.2, 250], [0.24, 300], [0.28, 340], [0.32, 380]]);
    assert.deepEqual(close.sent, []);
});

test('after a resume the frames are timed again from their first span at 1×, and a freeze after it sends waiting', () => {
    const { el, sent } = pacedVideo();
    el.dispatchEvent(new Event('pause'));
    el.dispatchEvent(new Event('playing'));
    paintAll(el, [[0.2, 1000], [0.21, 1040], [0.22, 1080], [0.23, 1120], [0.27, 1160], [0.31, 1200], [0.35, 1240], [0.39, 1280]]);
    assert.deepEqual(sent, [], 'the half-speed start sends nothing');
    paintAll(el, [[0.43, 1600]]);
    assert.deepEqual(sent, [['waiting', 0.43, undefined]], '280 ms behind the frame at 0.35 s, shown at 1740');
});

test('a paused video\'s frames send nothing, and an element event while a stall ends cancels its playing', () => {
    const paused = pacedVideo();
    paused.el.paused = true;
    paintAll(paused.el, [[0.2, 900]]);
    assert.deepEqual(paused.sent, []);

    const el = fakeElement({ frames: true });
    el.paused = false;
    const sent = [];
    const waits = [];
    const clock = { ...fakeClock, at: (t, cb) => waits.push(cb) };
    const pace = watchPace(el, (...shown) => sent.push(shown), clock);
    pace.timeFrom({ currentTime: 0.16, shownAt: 660 });
    paintAll(el, [[0.2, 500], [0.24, 540], [0.28, 580], [0.32, 620]]);
    assert.equal(waits.length, 1, 'back at 1× at 0.32 s, its playing waits for the frame');
    el.dispatchEvent(new Event('waiting'));
    waits.forEach((cb) => cb());
    assert.deepEqual(sent, [['waiting', 0.2]]);
});

test('a text target keeps what it receives before its document exists and draws it all on attach', () => {
    const drawn = [];
    const target = textTarget((d) => drawn.push(d));
    target.set('color', 'navy');
    target.family(['Tiresias', 'serif']);
    target.sheet('css/text.css');
    assert.deepEqual(drawn, []);
    target.attach();
    assert.deepEqual(drawn, [{ fonts: { color: 'navy', fontFamily: '"Tiresias", serif, "Noto Sans"' }, href: 'css/text.css' }]);
    target.set('fontSize', '40px');
    assert.equal(drawn.at(-1).fonts.fontSize, '40px');
});

test('an empty style draws no sheet rather than linking the page itself', () => {
    const drawn = [];
    const target = textTarget((d) => drawn.push(d));
    target.attach();
    target.sheet('a.css');
    target.sheet('');
    assert.equal(drawn.at(-1).href, '');
});

test('a framed page resolves its links from its bundle location and keeps its doctype first', () => {
    const framed = framedPage('<!DOCTYPE html><html><body><img src="a.png"></body></html>', 'http://bundle/app/page.html');
    assert.match(framed, /^<!DOCTYPE html><base href="http:\/\/bundle\/app\/page.html"><script>/);
    assert.ok(framed.endsWith('<html><body><img src="a.png"></body></html>'));
    assert.match(framedPage('<p>hi</p>', 'http://bundle/p.html'), /^<base href=/);
});
