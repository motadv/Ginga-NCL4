import { test } from 'node:test';
import assert from 'node:assert/strict';


import { createScene } from '../src/scene.js';

function sceneOnFakes({ now = () => 0 } = {}) {
    const built = [];
    const shown = new Set();
    const reports = [];
    const logs = [];

    function fakeRenderer({ timed, notKeptPrepared = false }) {
        return Object.assign((media, { onEnd, onMedia }) => {
            let loaded;
            let painted;
            let canPlay = false;
            let failure = null;
            const playableWaiters = [];
            const failWaiters = [];
            const orFail = (promise) => (failure ? Promise.reject(failure)
                : Promise.race([promise, new Promise((_, reject) => failWaiters.push(reject))]));
            const r = {
                media,
                calls: [],
                content: { style: {} },
                load: () => loaded(),
                fail: (error = new Error('404')) => { failure = error; failWaiters.forEach((reject) => reject(error)); },
                end: () => onEnd(),
                fire: (event, currentTime, shownAt) => onMedia(event, currentTime, shownAt),
                paint: (shown) => painted(shown),
                canPlay: () => { canPlay = true; playableWaiters.forEach((resolve) => resolve()); },
                ready: () => orFail(new Promise((resolve) => { loaded = resolve; })),
                playable: () => orFail(canPlay ? Promise.resolve() : new Promise((resolve) => playableWaiters.push(resolve))),
                displayed: () => orFail(new Promise((resolve) => { painted = resolve; })),
                play() { r.calls.push('play'); },
                pause() { r.calls.push('pause'); },
                seek(t) { r.calls.push(`seek ${t}`); },
                detach() { r.calls.push('detach'); shown.delete(r.content); },
            };
            if (timed) r.playhead = () => 0;
            if (notKeptPrepared) r.notKeptPrepared = true;
            r.draw = (batch) => r.calls.push(`draw ${batch.ops.length}`);
            r.read = async (read) => { r.calls.push(`read ${read.op}`); return { values: [read.op] }; };
            built.push(r);
            return r;
        }, { timed });
    }

    const scene = createScene({
        renderers: {
            'video/mp4': fakeRenderer({ timed: true }),
            'image/png': fakeRenderer({ timed: false }),
            'text/html': fakeRenderer({ timed: false, notKeptPrepared: true }),
            'application/x-ncl-NCLua': fakeRenderer({ timed: false, notKeptPrepared: true }),
        },
        surface: { attach: (content) => shown.add(content) },
        report: (e) => { if (e.kind === 'log') logs.push(e); else reports.push(e); },
        now,
    });
    return { scene, built, shown, reports, logs };
}

const video = { path: 'v', mime: 'video/mp4', src: 'v.mp4' };
const target = (path, target) => ({ kind: 'target', path, target });
const start = (media) => target(media.path, { state: 'OCCURRING', media, restart: true, occurrence: media.occurrence,
    ...(media.from > 0 && { playhead: media.from }) });
const prepare = (media) => target(media.path, { prepared: media });
const releasePreparation = ({ path }) => target(path, { prepared: null });
const stop = ({ path }) => target(path, { state: 'SLEEPING' });
const pause = ({ path }) => target(path, { state: 'PAUSED' });
const resume = ({ path }) => target(path, { state: 'OCCURRING' });
const holdFrame = ({ path }) => target(path, { state: 'FROZEN' });
const changeProperties = ({ path, properties }) => target(path, { properties });
const seek = ({ path, time }) => target(path, { seek: time });
const pausePreparation = ({ path }) => target(path, { preparationPaused: true });
const resumePreparation = ({ path }) => target(path, { preparationPaused: false });
const flush = () => new Promise((r) => setTimeout(r, 0));

test('START after PREPARE presents the prepared renderer instead of building a new one', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(prepare(video));
    assert.equal(shown.size, 0, 'a prepared media is not presented');

    scene.receive(start(video));
    assert.equal(built.length, 1);
    assert.ok(shown.has(built[0].content));
    assert.deepEqual(built[0].calls, ['play']);
});

test('DISCARD_PREPARATION drops the prepared renderer, so a later START builds afresh', async () => {
    const { scene, built, shown, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(releasePreparation({ path: 'v' }));
    built[0].load();
    await flush();
    assert.deepEqual(reports, [], 'a discarded preparation reports no stops');

    scene.receive(start(video));
    assert.equal(built.length, 2);
    assert.ok(shown.has(built[1].content));
});

test('a preparation reports stops once its content is loaded', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    built[0].load();
    await flush();
    assert.deepEqual(reports, [{ kind: 'preparation', path: 'v', transition: 'stops' }]);
});

const preparationReports = (reports) => reports.filter((e) => e.kind === 'preparation');
const toEngine = (reports) => reports.filter((e) => e.kind !== 'scene-change').map((e) => e.kind);
const stops = (path) => ({ kind: 'preparation', path, transition: 'stops' });

const aborts = (path) => ({ kind: 'preparation', path, transition: 'aborts' });
const loadErrors = (logs) => logs.filter((e) => e.type === 'error' && e.msg.startsWith('Falha ao carregar'));

test('a preparation whose content fails to load reports aborts, never stops, and logs the error once', async () => {
    const { scene, built, reports, logs } = sceneOnFakes();
    scene.receive(prepare(video));
    built[0].fail();
    await flush();
    assert.deepEqual(reports, [aborts('v')]);
    assert.equal(loadErrors(logs).length, 1);
    assert.deepEqual(built[0].calls, ['detach'], 'the failed buffer is dropped');
});

test('a START on a preparation whose content fails to load reports aborts, no displayBegan, and presents nothing', async () => {
    const { scene, built, shown, reports, logs } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(start({ ...video, occurrence: 1 }));
    built[0].fail();
    await flush();
    assert.deepEqual(toEngine(reports), ['preparation']);
    assert.deepEqual(preparationReports(reports), [aborts('v')]);
    assert.equal(shown.size, 0);
    assert.equal(loadErrors(logs).length, 1);
    assert.deepEqual(scene.view(), []);
});

test('a START built afresh whose content fails to load reports aborts and presents nothing', async () => {
    const { scene, built, shown, reports } = sceneOnFakes();
    scene.receive(start({ ...video, occurrence: 1 }));
    built[0].fail();
    await flush();
    assert.deepEqual(toEngine(reports), ['preparation']);
    assert.deepEqual(preparationReports(reports), [aborts('v')]);
    assert.equal(shown.size, 0);
});

test('a discarded preparation whose load then fails reports nothing', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(releasePreparation({ path: 'v' }));
    built[0].fail();
    await flush();
    assert.deepEqual(reports, []);
});

test('a PREPARE with no START reports stops when the content can play through, not when it can start', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    built[0].canPlay();
    await flush();
    assert.deepEqual(reports, [], 'canplay alone is no preparation stops');
    built[0].load();
    await flush();
    assert.deepEqual(reports, [stops('v')]);
});

test('a START during a preparation reports stops once the content can start, before displayBegan, presenting the same renderer', async () => {
    const { scene, built, shown, reports } = sceneOnFakes({ now: () => 5 });
    scene.receive(prepare(video));
    scene.receive(start({ ...video, occurrence: 1 }));
    assert.equal(built.length, 1, 'the START takes over the loading buffer');
    assert.ok(shown.has(built[0].content));

    built[0].canPlay();
    await flush();
    assert.deepEqual(preparationReports(reports), [stops('v')]);

    built[0].paint({ currentTime: 0, shownAt: 5 });
    built[0].load();
    await flush();
    assert.deepEqual(toEngine(reports), ['preparation', 'displayBegan'], 'stops is reported once');
});

test('a START on a preparation that can already start reports stops at once', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    built[0].canPlay();
    await flush();
    scene.receive(start({ ...video, occurrence: 1 }));
    await flush();
    assert.deepEqual(preparationReports(reports), [stops('v')]);
});

test('a display that begins before its preparation stops reports stops first', async () => {
    const { scene, built, reports } = sceneOnFakes({ now: () => 5 });
    scene.receive(prepare(video));
    scene.receive(start({ ...video, occurrence: 1 }));
    built[0].paint({ currentTime: 0, shownAt: 5 });
    await flush();
    assert.deepEqual(toEngine(reports), ['preparation', 'displayBegan']);
    built[0].canPlay();
    await flush();
    assert.equal(preparationReports(reports).length, 1);
});

test('a natural end of the presented renderer reaches the report sink', () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start(video));
    built[0].end();
    assert.deepEqual(reports.filter((e) => e.kind === 'onEnd'), [{ kind: 'onEnd', path: 'v' }]);
});

test('a renderer replaced by a START of other content no longer reports its end', () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(start({ ...video, src: 'w.mp4' }));
    built[0].end();
    assert.deepEqual(reports.filter((e) => e.kind === 'onEnd'), []);
    assert.ok(built[0].calls.includes('detach'));
});








test('an app swap empties the Scene, buffers included', async () => {
    const { scene, built, shown, reports } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(prepare({ path: 'i', mime: 'image/png', src: 'i.png' }));
    scene.receive({ kind: 'appSwap' });
    built[1].load();
    await flush();
    assert.equal(shown.size, 0);
    assert.deepEqual(scene.view(), []);
    assert.deepEqual(reports.filter((e) => e.kind === 'preparation'), []);
});

test('SET applies only the properties it carries, without restarting the media', () => {
    const { scene, built } = sceneOnFakes();
    const left = { fraction: 0, px: 10 };
    const width = { fraction: 0.5, px: 0 };
    scene.receive(start({ ...video, properties: { left, width } }));
    scene.receive(changeProperties({ path: 'v', properties: { top: { fraction: 0, px: 20 } } }));
    assert.equal(built.length, 1);
    assert.deepEqual(built[0].calls, ['play']);
    assert.equal(built[0].content.style.top, '20px');
    assert.equal(built[0].content.style.left, '10px');
    assert.deepEqual(scene.view()[0].properties.width, width);
});

test('a property name the Player does not know is kept and changes nothing on stage', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start({ ...video, properties: { zIndex: 3 } }));
    const style = { ...built[0].content.style };
    scene.receive(changeProperties({ path: 'v', properties: { balanceLevel: 0.2 } }));
    assert.deepEqual(built[0].content.style, style);
    assert.equal(scene.view()[0].properties.balanceLevel, 0.2);
    assert.deepEqual(built[0].calls, ['play']);
});

test('a START missing a presentation property logs a contract error naming it and fills nothing', () => {
    const { scene, built, logs } = sceneOnFakes();
    const { properties } = placedMedia;
    const { width, ...rest } = properties;
    scene.receive(start({ ...video, path: 'menu/video', properties: rest }));
    assert.equal(built[0].content.style.width, undefined);
    const errors = logs.filter((l) => l.type === 'error');
    assert.equal(errors.length, 1);
    assert.match(errors[0].msg, /menu\/video/);
    assert.match(errors[0].msg, /\bwidth\b/);
});

test('a START carrying every presentation property logs no contract error', () => {
    const { scene, logs } = sceneOnFakes();
    scene.receive(start(placedMedia));
    assert.deepEqual(logs.filter((l) => l.type === 'error'), []);
});

test('a MIME type with no renderer shows nothing and breaks nothing else', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start({ path: 'app', mime: 'application/x-ncl360', src: 'app.ncl360' }));
    scene.receive(start(video));
    assert.equal(built.length, 1);
    assert.deepEqual([...shown], [built[0].content]);
    assert.deepEqual(scene.view().map((o) => o.path), ['v'], 'nothing is on stage for it');
});

test('a MIME type with no renderer never reports a natural end and is logged once', async () => {
    const { scene, reports, logs } = sceneOnFakes();
    const scene360 = (path) => ({ path, mime: 'application/x-ncl360', src: `${path}.ncl360` });
    scene.receive(start(scene360('a')));
    scene.receive(start(scene360('b')));
    scene.receive(stop({ path: 'a' }));
    scene.receive(start(scene360('a')));
    await flush();
    assert.deepEqual(reports.filter((e) => e.kind === 'onEnd'), []);
    const about = logs.filter((l) => !l.type.startsWith('cmd-') && l.msg.includes('application/x-ncl360'));
    assert.equal(about.length, 1, 'the echo of each Command aside, the type is logged once');
});

test('a preparation of a MIME type with no renderer stops at once, as it has nothing to buffer', async () => {
    const { scene, reports } = sceneOnFakes();
    scene.receive(prepare({ path: 'app', mime: 'application/x-ncl360', src: 'app.ncl360' }));
    await flush();
    assert.deepEqual(reports, [{ kind: 'preparation', path: 'app', transition: 'stops' }]);
});

test('a START from a time seeks the timed renderer there before it plays it', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start({ ...video, from: 3, occurrence: 1 }));
    assert.deepEqual(built[0].calls, ['seek 3', 'play']);
});

test('a START from a time seeks a prepared renderer there before it plays it', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(start({ ...video, from: 3, occurrence: 1 }));
    assert.deepEqual(built[0].calls, ['seek 3', 'play']);
});

test('an untimed renderer ignores the time a START starts from', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start({ path: 'i', mime: 'image/png', src: 'i.png', from: 3, occurrence: 1 }));
    assert.deepEqual(built[0].calls, ['play']);
});

test('START builds afresh when the preparation was for other content', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(start({ ...video, src: 'other.mp4' }));
    assert.equal(built.length, 2);
    assert.ok(built[0].calls.includes('detach'), 'the stale buffer is dropped');
    assert.deepEqual([...shown], [built[1].content]);
});

const placedMedia = {
    path: 'menu/video', mime: 'video/mp4', src: 'media/clip.mp4', anchor: 'chorus', from: 2.5, occurrence: 7,
    properties: { left: { fraction: 0.1, px: 0 }, top: { fraction: 0, px: 20 }, width: { fraction: 0.5, px: 0 },
        height: { fraction: 1, px: -130 }, zIndex: 2, visible: true, transparency: 0.3, soundLevel: 1,
        background: 'transparent', fontFamily: ['Noto Sans'], fontSize: 22, fontStyle: 'normal', fontVariant: 'normal',
        fontWeight: 'normal', fontColor: 'black', style: '' },
};
const selectedButton = { path: 'menu/button', state: 'selected', borderColor: 'green',
    borderWidth: 3, borderTransparency: 0.3, src: 'media/button-pressed.png' };

test('the START example presents its object, playing from its from, in its region', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start(placedMedia));
    assert.ok(shown.has(built[0].content));
    assert.deepEqual(built[0].calls, ['seek 2.5', 'play']);
    const [object] = scene.view();
    assert.equal(object.path, 'menu/video');
    const { left, top, height, zIndex, opacity, visibility } = built[0].content.style;
    assert.deepEqual([left, top, height], ['10%', '20px', 'calc(100% - 130px)']);
    assert.deepEqual([zIndex, opacity, visibility], ['2', '0.7', 'visible']);
});

test('the PREPARE example buffers its anchor off stage, from where it begins', async () => {
    const { scene, built, shown, reports } = sceneOnFakes();
    scene.receive(prepare(placedMedia));
    built[0].load();
    await flush();
    assert.equal(shown.size, 0);
    assert.deepEqual(built[0].calls, ['seek 2.5']);
    assert.deepEqual(reports, [{ kind: 'preparation', path: 'menu/video', transition: 'stops' }]);
});

test('a START of the prepared anchor presents the prepared renderer', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(prepare(placedMedia));
    scene.receive(start(placedMedia));
    assert.equal(built.length, 1);
    assert.ok(shown.has(built[0].content));
});

test('a START of another anchor builds afresh and drops the prepared renderer (A.4.2.10 p.184)', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(prepare(placedMedia));
    scene.receive(start({ ...placedMedia, anchor: 'verse' }));
    assert.equal(built.length, 2);
    assert.ok(built[0].calls.includes('detach'), 'the other anchor\'s buffer is dropped');
    assert.deepEqual([...shown], [built[1].content]);
});

test('a PREPARE of another anchor replaces the prepared one', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(prepare({ ...video, anchor: 'a1', from: 2 }));
    scene.receive(prepare({ ...video, anchor: 'a2', from: 6 }));
    assert.ok(built[0].calls.includes('detach'));
    scene.receive(start({ ...video, anchor: 'a2', from: 6, occurrence: 1 }));
    assert.equal(built.length, 2);
    assert.deepEqual([...shown], [built[1].content]);
});

test('the STOP example takes the object it names off stage', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(placedMedia));
    scene.receive(stop({ path: placedMedia.path }));
    assert.equal(built[0].content.style.display, 'none');
    assert.deepEqual(scene.view(), []);
});

test('the SET example changes the property it names', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(placedMedia));
    scene.receive(changeProperties({ path: placedMedia.path, properties: { top: { fraction: 0.3, px: 0 } } }));
    assert.equal(built[0].content.style.top, '30%');
    assert.equal(built[0].content.style.left, '10%', 'what the SET leaves out stays');
});

test('the SEEK example moves the playhead of the object it names', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(placedMedia));
    scene.receive(seek({ path: placedMedia.path, time: 12.5 }));
    assert.deepEqual(built[0].calls, ['seek 2.5', 'play', 'seek 12.5']);
});


test('FREEZE pauses the object on its frame and keeps it on stage', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(holdFrame({ path: 'v' }));
    assert.deepEqual(built[0].calls, ['play', 'pause']);
    assert.ok(shown.has(built[0].content));
    assert.deepEqual(scene.view().map((o) => o.state), ['FROZEN']);
});

test('a frozen object never reports a natural end', () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(holdFrame({ path: 'v' }));
    built[0].end();
    assert.deepEqual(reports.filter((e) => e.kind === 'onEnd'), []);
});

test('a START of a frozen object plays its content again from its start', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(holdFrame({ path: 'v' }));
    scene.receive(start(video));
    assert.deepEqual([...shown], [built[0].content]);
    assert.deepEqual(built[0].calls, ['play', 'pause', 'seek 0', 'play']);
    assert.deepEqual(scene.view().map((o) => o.state), ['OCCURRING']);
});

test('a STOP takes a frozen object off stage', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(holdFrame({ path: 'v' }));
    scene.receive(stop({ path: 'v' }));
    assert.equal(built[0].content.style.display, 'none');
    assert.deepEqual(scene.view(), []);
});

test('the FREEZE example freezes the object it names', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(placedMedia));
    scene.receive(holdFrame({ path: placedMedia.path }));
    assert.deepEqual(built[0].calls, ['seek 2.5', 'play', 'pause']);
    assert.deepEqual(scene.view().map((o) => [o.path, o.state]), [['menu/video', 'FROZEN']]);
});



const STYLE = { focused: { borderColor: 'blue', borderWidth: 3, borderTransparency: 0 },
    selected: { borderColor: 'green', borderWidth: 3, borderTransparency: 0 } };
const focusOn = (path, state = 'focused', more = {}) =>
    ({ kind: 'focus', focus: { path, state, ...STYLE[state], ...more } });
const noFocus = { kind: 'focus', focus: null };
const outline = (r) => r.content.style.outlineColor || '';
const image = { path: 'i', mime: 'image/png', src: 'i.png' };

test('a focus message highlights the object it names, and only that one', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(start(image));
    scene.receive(focusOn('v'));
    assert.notEqual(outline(built[0]), '');
    assert.equal(outline(built[1]), '');

    scene.receive({ kind: 'focus', path: 'v', focus: null });
    scene.receive(focusOn('i'));
    assert.equal(outline(built[0]), '', 'the highlight leaves the object Focus left');
    assert.notEqual(outline(built[1]), '');
});

test('a selected Focus is highlighted unlike a focused one', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(focusOn('v'));
    const focusedColour = outline(built[0]);
    scene.receive(focusOn('v', 'selected'));
    assert.notEqual(outline(built[0]), '');
    assert.notEqual(outline(built[0]), focusedColour);
    assert.deepEqual(scene.view().map((o) => o.focus), ['selected']);
});

test('an empty focus message clears the highlight', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(focusOn('v'));
    scene.receive(noFocus);
    assert.equal(outline(built[0]), '');
    assert.deepEqual(scene.view().map((o) => o.focus), [null]);
});

test('Focus retained before its object arrives is drawn once the object is on stage', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(focusOn('v'));
    scene.receive(start(video));
    assert.notEqual(outline(built[0]), '');
});

test('a restarted object in Focus keeps its highlight', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(focusOn('v'));
    scene.receive(start(video));
    assert.notEqual(outline(built[0]), '');
});

test('an app swap drops the Focus of the previous app', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(focusOn('v'));
    scene.receive({ kind: 'appSwap' });
    scene.receive(start(video));
    assert.equal(outline(built[0]), '');
});

test('the focus example highlights its object selected', () => {
    const { scene } = sceneOnFakes();
    scene.receive(start({ path: 'menu/button', mime: 'image/png', src: 'b.png' }));
    scene.receive({ kind: 'focus', focus: selectedButton });
    assert.deepEqual(scene.view().map((o) => [o.path, o.focus]), [['menu/button', 'selected']]);
});

const startButton = () => start({ ...placedMedia, path: 'menu/button', mime: 'image/png', src: 'b.png' });

test('the focus example draws its border as received and logs no contract error', () => {
    const { scene, built, logs } = sceneOnFakes();
    scene.receive(startButton());
    scene.receive({ kind: 'focus', focus: selectedButton });
    const style = built.at(-1).content.style;
    assert.deepEqual([style.outlineStyle, style.outlineWidth, style.outlineColor],
        ['solid', '3px', 'color-mix(in srgb, green 70%, transparent)']);
    assert.deepEqual(logs.filter((l) => l.type === 'error'), []);
});

for (const field of Object.keys(selectedButton).filter((k) => k.startsWith('border'))) {
    test(`a focus missing ${field} logs a contract error naming it and draws no default`, () => {
        const { scene, built, logs } = sceneOnFakes();
        scene.receive(startButton());
        const focus = { ...selectedButton };
        delete focus[field];
        scene.receive({ kind: 'focus', focus });
        for (const r of built) assert.equal(r.content.style.outlineStyle ?? '', '');
        const errors = logs.filter((l) => l.type === 'error');
        assert.equal(errors.length, 1);
        assert.match(errors[0].msg, /menu\/button/);
        assert.match(errors[0].msg, new RegExp(`\\b${field}\\b`));
    });
}

test('the highlight is drawn in the colour, width and transparency the focus payload gives', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(focusOn('v', 'focused', { borderColor: 'red', borderWidth: 5 }));
    const style = built[0].content.style;
    assert.deepEqual([style.outlineColor, style.outlineWidth, style.outlineOffset], ['red', '5px', '0px']);

    scene.receive(focusOn('v', 'focused', { borderColor: 'red', borderWidth: -2, borderTransparency: 0.3 }));
    assert.deepEqual([style.outlineColor, style.outlineWidth, style.outlineOffset],
        ['color-mix(in srgb, red 70%, transparent)', '2px', '-2px'], 'a negative width is drawn over the content');

    scene.receive(focusOn('v', 'focused', { borderWidth: 0 }));
    assert.equal(style.outlineStyle, '', 'a zero width draws no border');
});

test('a focus src shows that content, of the same type, instead of the object while it holds Focus', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start(image));
    scene.receive(focusOn('i', 'focused', { src: 'i-on.png' }));
    const [own, alt] = built;
    assert.deepEqual(alt.media, { mime: 'image/png', src: 'i-on.png' });
    assert.ok(shown.has(alt.content));
    assert.equal(own.content.style.display, 'none');
    assert.notEqual(outline(alt), '', 'the highlight is on the content shown');

    scene.receive(focusOn('i', 'selected', { src: 'i-pressed.png' }));
    assert.ok(!shown.has(alt.content));
    assert.equal(built[2].media.src, 'i-pressed.png');
    assert.ok(shown.has(built[2].content));

    scene.receive(noFocus);
    assert.ok(!shown.has(built[2].content));
    assert.equal(own.content.style.display, '');
});

test('the alternative content takes the properties set on its object and leaves with it', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start(image));
    scene.receive(focusOn('i', 'focused', { src: 'i-on.png' }));
    scene.receive(changeProperties({ path: 'i', properties: { zIndex: 4 } }));
    assert.equal(built[1].content.style.zIndex, '4');

    scene.receive(stop({ path: 'i' }));
    assert.ok(!shown.has(built[1].content));
});

const displayReports = (reports) => reports.filter((e) => e.kind === 'displayBegan');

test('a START of a video reports displayBegan with its occurrence on its first painted frame', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start(placedMedia));
    await flush();
    assert.deepEqual(displayReports(reports), [], 'nothing before the first frame');

    built[0].paint({ currentTime: 2.5, shownAt: 1767225600310 });
    await flush();
    assert.deepEqual(displayReports(reports), [
        { kind: 'displayBegan', path: 'menu/video', occurrence: 7, currentTime: 2.5, shownAt: 1767225600310 },
    ]);
});

test('a START of an image reports displayBegan with no currentTime once it is loaded and painted', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start({ path: 'i', mime: 'image/png', src: 'i.png', from: 0, occurrence: 3 }));
    built[0].paint({ shownAt: 42 });
    await flush();
    assert.deepEqual(displayReports(reports), [{ kind: 'displayBegan', path: 'i', occurrence: 3, shownAt: 42 }]);
});

test('a START of a MIME type with no renderer reports displayBegan at once', async () => {
    const { scene, reports } = sceneOnFakes({ now: () => 99 });
    scene.receive(start({ path: 'lua', mime: 'application/x-ncl360', src: 'a.ncl360', from: 0, occurrence: 4 }));
    await flush();
    assert.deepEqual(displayReports(reports), [{ kind: 'displayBegan', path: 'lua', occurrence: 4, shownAt: 99 }]);
});

test('a START replaced or stopped before its display began is not answered', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start({ ...video, from: 0, occurrence: 1 }));
    scene.receive(start({ ...video, src: 'w.mp4', from: 0, occurrence: 2 }));
    scene.receive(stop({ path: 'v' }));
    built[0].paint({ currentTime: 0, shownAt: 1 });
    built[1].paint({ currentTime: 0, shownAt: 2 });
    await flush();
    assert.deepEqual(displayReports(reports), []);
});


const shownReports = (reports) => reports.filter((e) => ['seeked', 'resumed', 'stalled', 'playing'].includes(e.kind));

async function displayedVideo() {
    const fakes = sceneOnFakes({ now: () => 500 });
    fakes.scene.receive(start({ ...video, from: 0, occurrence: 1 }));
    fakes.built[0].paint({ currentTime: 0, shownAt: 1 });
    await flush();
    return { ...fakes, v: fakes.built[0] };
}

test('a SEEK of a playing video reports seeked on its seeked event, with the time shown', async () => {
    const { scene, v, reports } = await displayedVideo();
    scene.receive(seek({ path: 'v', time: 10 }));
    v.fire('waiting', 3);
    v.fire('seeked', 10);
    v.fire('playing', 10);
    assert.deepEqual(shownReports(reports), [{ kind: 'seeked', path: 'v', occurrence: 1, currentTime: 10, shownAt: 500 }]);
});

test('a SEEK of a paused video reports nothing: its playhead does not run', async () => {
    const { scene, v, reports } = await displayedVideo();
    scene.receive(pause({ path: 'v' }));
    scene.receive(seek({ path: 'v', time: 10 }));
    v.fire('seeked', 10);
    assert.deepEqual(shownReports(reports), []);
});

test('a RESUME reports resumed on the playing event that follows it', async () => {
    const { scene, v, reports } = await displayedVideo();
    scene.receive(pause({ path: 'v' }));
    scene.receive(resume({ path: 'v' }));
    v.fire('playing', 4);
    v.fire('playing', 4);
    assert.deepEqual(shownReports(reports), [{ kind: 'resumed', path: 'v', occurrence: 1, currentTime: 4, shownAt: 500 }]);
});

test('a playing video that waits for data reports stalled, then playing once it moves again', async () => {
    const { v, reports } = await displayedVideo();
    v.fire('waiting', 6);
    v.fire('waiting', 6);
    v.fire('playing', 6);
    assert.deepEqual(shownReports(reports), [
        { kind: 'stalled', path: 'v', occurrence: 1, currentTime: 6, shownAt: 500 },
        { kind: 'playing', path: 'v', occurrence: 1, currentTime: 6, shownAt: 500 },
    ]);
});

test('a playing video back from a stall at a frame shown at a known time reports playing at that time', async () => {
    const { v, reports } = await displayedVideo();
    v.fire('waiting', 0.28);
    v.fire('playing', 0.4, 1200);
    assert.deepEqual(shownReports(reports), [
        { kind: 'stalled', path: 'v', occurrence: 1, currentTime: 0.28, shownAt: 500 },
        { kind: 'playing', path: 'v', occurrence: 1, currentTime: 0.4, shownAt: 1200 },
    ]);
});

test('a video waiting for data before its display began reports no stall', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start({ ...video, from: 0, occurrence: 1 }));
    built[0].fire('waiting', 0);
    built[0].fire('playing', 0);
    assert.deepEqual(shownReports(reports), []);
});

test('a replaced renderer reports nothing of its media events', async () => {
    const { scene, v, reports } = await displayedVideo();
    scene.receive(stop({ path: 'v' }));
    v.fire('waiting', 6);
    assert.deepEqual(shownReports(reports), []);
});

test('a restart before the display began answers only the latest START', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start({ ...video, from: 0, occurrence: 1 }));
    scene.receive(start({ ...video, from: 0, occurrence: 2 }));
    built[0].paint({ currentTime: 0, shownAt: 5 });
    await flush();
    assert.deepEqual(displayReports(reports), [{ kind: 'displayBegan', path: 'v', occurrence: 2, currentTime: 0, shownAt: 5 }]);
});

test('a restart after a natural end reuses the prepared renderer from its start', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start({ ...video, from: 0, occurrence: 1 }));
    built[0].end();
    scene.receive(start({ ...video, from: 0, occurrence: 2 }));
    assert.equal(built.length, 1);
    assert.deepEqual([...shown], [built[0].content]);
    assert.deepEqual(built[0].calls, ['play', 'pause', 'seek 0', 'play']);
});

test('a restart is answered on the first frame painted after it', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start({ ...video, from: 0, occurrence: 1 }));
    built[0].paint({ currentTime: 0, shownAt: 1 });
    await flush();
    built[0].end();
    scene.receive(start({ ...video, from: 0, occurrence: 2 }));
    await flush();
    assert.deepEqual(displayReports(reports).map((e) => e.occurrence), [1]);
    built[0].paint({ currentTime: 0, shownAt: 2 });
    await flush();
    assert.deepEqual(displayReports(reports).map((e) => e.occurrence), [1, 2]);
});

test('a restart consumes a preparation of the content kept on stage', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(prepare(video));
    scene.receive(start(video));
    assert.ok(built[1].calls.includes('detach'));
});

test('a START of other content builds a new renderer in place of the one on stage', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(start({ ...video, src: 'w.mp4' }));
    assert.equal(built.length, 2);
    assert.ok(built[0].calls.includes('detach'));
    assert.deepEqual([...shown], [built[1].content]);
});

test('a restart keeps the alternative content shown, with the START\'s properties in place of those set since', () => {
    const { scene, built, shown } = sceneOnFakes();
    const { properties } = placedMedia;
    scene.receive(start({ ...image, properties: { ...properties, zIndex: 1 } }));
    scene.receive(changeProperties({ path: 'i', properties: { visible: false } }));
    scene.receive(focusOn('i', 'focused', { src: 'i-on.png' }));
    scene.receive(start({ ...image, properties: { ...properties, zIndex: 2 } }));
    const [own, alt] = built;
    assert.equal(built.length, 2, 'the image and its alternative are both kept');
    assert.deepEqual([...shown], [own.content, alt.content]);
    assert.equal(own.content.style.display, 'none');
    for (const r of [own, alt]) {
        assert.equal(r.content.style.zIndex, '2');
        assert.equal(r.content.style.visibility, 'visible');
    }
});

test('a restart plays the alternative content of a video again from its start', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(focusOn('v', 'focused', { src: 'v-on.mp4' }));
    scene.receive(start(video));
    assert.equal(built.length, 2);
    assert.deepEqual(built[1].calls, ['play', 'seek 0', 'play']);
});

test('content that loads while its preparation is paused reports stops only after RESUME_PREPARATION', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(placedMedia));
    scene.receive(pausePreparation({ path: placedMedia.path }));
    built[0].load();
    await flush();
    assert.deepEqual(reports, [], 'no stops while paused');

    scene.receive(resumePreparation({ path: placedMedia.path }));
    await flush();
    assert.deepEqual(reports, [stops('menu/video')]);
});

test('a preparation resumed before its content loads reports stops when it loads', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(pausePreparation({ path: 'v' }));
    scene.receive(resumePreparation({ path: 'v' }));
    assert.deepEqual(reports, []);
    built[0].load();
    await flush();
    assert.deepEqual(reports, [stops('v')]);
});

test('a paused preparation a START takes over holds its stops until RESUME_PREPARATION', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(pausePreparation({ path: 'v' }));
    scene.receive(start({ ...video, occurrence: 1 }));
    built[0].canPlay();
    await flush();
    assert.deepEqual(preparationReports(reports), []);
    scene.receive(resumePreparation({ path: 'v' }));
    await flush();
    assert.deepEqual(preparationReports(reports), [stops('v')]);
});

test('a STOP keeps the renderer as the prepared slot, and the next START presents it from the anchor\'s start', () => {
    const { scene, built, shown } = sceneOnFakes();
    const a1 = { ...video, anchor: 'a1', from: 2 };
    scene.receive(prepare(a1));
    scene.receive(start({ ...a1, occurrence: 1 }));
    scene.receive(stop({ path: 'v' }));
    assert.equal(built[0].content.style.display, 'none', 'the stopped object is off stage');
    assert.deepEqual(built[0].calls, ['seek 2', 'seek 2', 'play', 'pause', 'seek 2']);
    assert.deepEqual(scene.view(), []);

    scene.receive(start({ ...a1, occurrence: 2 }));
    assert.equal(built.length, 1);
    assert.deepEqual([...shown], [built[0].content]);
    assert.equal(built[0].content.style.display, '');
    assert.deepEqual(built[0].calls.slice(5), ['seek 2', 'play']);
    assert.deepEqual(scene.view().map((o) => o.state), ['OCCURRING']);
});

test('DISCARD_PREPARATION after a STOP drops the kept renderer, so a later START builds afresh', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start({ ...video, occurrence: 1 }));
    scene.receive(stop({ path: 'v' }));
    scene.receive(releasePreparation({ path: 'v' }));
    assert.ok(built[0].calls.includes('detach'));

    scene.receive(start({ ...video, occurrence: 2 }));
    assert.equal(built.length, 2);
    assert.ok(shown.has(built[1].content));
});

test('a STOP before a taken-over preparation loads keeps it in the slot, which still reports its stops', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(prepare(video));
    scene.receive(start({ ...video, occurrence: 1 }));
    scene.receive(stop({ path: 'v' }));
    built[0].canPlay();
    await flush();
    assert.deepEqual(preparationReports(reports), [stops('v')]);
});

test('a START of other content than the kept renderer\'s puts its new renderer on stage', () => {
    const { scene, built, shown } = sceneOnFakes();
    scene.receive(start({ ...video, occurrence: 1 }));
    scene.receive(stop({ path: 'v' }));
    scene.receive(start({ ...video, src: 'w.mp4', occurrence: 2 }));
    assert.ok(built[0].calls.includes('detach'));
    assert.deepEqual([...shown].filter((c) => c.style.display !== 'none'), [built[1].content]);
    assert.ok(shown.has(built[1].content));
});

test('a STOP withdraws an HTML page, which would run on hidden, so its next START loads it again', () => {
    const { scene, built } = sceneOnFakes();
    const page = { path: 'p', mime: 'text/html', src: 'p.html' };
    scene.receive(start({ ...page, occurrence: 1 }));
    scene.receive(stop({ path: 'p' }));
    assert.ok(built[0].calls.includes('detach'));
    scene.receive(start({ ...page, occurrence: 2 }));
    assert.equal(built.length, 2);
});

test('a canvas batch reaches the renderer of its object on the stage, and none off it', () => {
    const { scene, built } = sceneOnFakes();
    const batch = { width: 10, height: 10, ops: [{ canvas: 0, op: 'clear', args: [0, 0, 10, 10] }] };
    scene.receive({ kind: 'canvas', path: 'lua', batch });
    assert.equal(built.length, 0, 'a batch for an object off the stage builds nothing');
    scene.receive(start({ path: 'lua', mime: 'application/x-ncl-NCLua', src: 'main.lua', occurrence: 1 }));
    scene.receive({ kind: 'canvas', path: 'lua', batch });
    assert.deepEqual(built[0].calls.filter((c) => c.startsWith('draw')), ['draw 1']);
});

test('a canvas read is answered by the renderer of its object, and off the stage with an error (ADR nclua)', async () => {
    const { scene, built, reports } = sceneOnFakes();
    const read = { id: '3', width: 10, height: 10, ops: [], canvas: 0, op: 'measureText', args: ['hi'] };
    scene.receive({ kind: 'canvas-read', path: 'lua', read });
    await flush();
    assert.equal(built.length, 0, 'a read for an object off the stage builds nothing');
    const offStage = reports.find((e) => e.kind === 'canvas-answer');
    assert.equal(offStage.id, '3');
    assert.match(offStage.answer.error, /not on the stage/);
    scene.receive(start({ path: 'lua', mime: 'application/x-ncl-NCLua', src: 'main.lua', occurrence: 1 }));
    scene.receive({ kind: 'canvas-read', path: 'lua', read });
    await flush();
    assert.deepEqual(built[0].calls.filter((c) => c.startsWith('read')), ['read measureText']);
    assert.deepEqual(reports.filter((e) => e.kind === 'canvas-answer').at(-1), { kind: 'canvas-answer', path: 'lua', id: '3', answer: { values: ['measureText'] } });
});

test('a stopped NCLua object keeps no canvas for its next start (ADR nclua)', () => {
    const { scene, built } = sceneOnFakes();
    const presentation = start({ path: 'lua', mime: 'application/x-ncl-NCLua', src: 'main.lua', occurrence: 1 });
    scene.receive(presentation);
    scene.receive(stop({ path: 'lua' }));
    assert.ok(built[0].calls.includes('detach'));
    scene.receive(presentation);
    assert.equal(built.length, 2, 'the next start draws on a renderer of its own');
});

test('a natural end keeps the last frame when the retained freeze value is true (A.4.2.9, A.3.9 p.127)', () => {
    const { scene, built, shown, reports } = sceneOnFakes();
    scene.receive(start({ ...video, properties: { freeze: true } }));
    built[0].end();
    assert.ok(shown.has(built[0].content));
    assert.deepEqual(scene.view().map((o) => o.state), ['FROZEN']);
    assert.equal(reports.filter((e) => e.kind === 'onEnd').length, 1);
    scene.receive(stop({ path: 'v' }));
    assert.deepEqual(scene.view(), []);
});

test('a prepared false value before a stop releases the presented buffer instead of keeping it (A.4.2.10 p.184)', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(releasePreparation({ path: 'v' }));
    scene.receive(stop({ path: 'v' }));
    assert.ok(built[0].calls.includes('detach'));
    scene.receive(start(video));
    assert.equal(built.length, 2);
});

test('two documents can highlight their own focused media independently', () => {
    const { scene, built } = sceneOnFakes();
    scene.receive(start(video));
    scene.receive(start(image));
    scene.receive(focusOn('v'));
    scene.receive(focusOn('i'));
    scene.receive({ kind: 'focus', path: 'v', focus: null });
    assert.equal(outline(built[0]), '');
    assert.notEqual(outline(built[1]), '');
});

test('a natural end with freeze false hides its content and reports once without waiting for a snapshot (A.4.2.9)', () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(start({ ...video, properties: { freeze: false } }));
    built[0].end();
    built[0].end();
    assert.deepEqual(scene.view(), []);
    assert.equal(reports.filter((e) => e.kind === 'onEnd').length, 1);
});

test('a seek that first presents a late subscriber reports the sought frame, without answering a start (A.4.2.11)', async () => {
    const { scene, built, reports } = sceneOnFakes();
    scene.receive(target('v', { state: 'OCCURRING', media: video, seek: 12.5, playhead: 12.5, occurrence: 3 }));
    assert.deepEqual(built[0].calls, ['seek 12.5', 'play']);
    built[0].paint({ currentTime: 12.5, shownAt: 42 });
    await flush();
    assert.deepEqual(displayReports(reports), []);
    assert.deepEqual(shownReports(reports), [{ kind: 'seeked', path: 'v', occurrence: 3, currentTime: 12.5, shownAt: 42 }]);
});

test('catchUp mounts untimed media silently, takes late properties and canvas flushes, and never reports displayBegan or aborts', async () => {
    const { scene, built, shown, reports, logs } = sceneOnFakes();
    const bg = { path: 'bg', mime: 'image/png', src: 'bg.png', properties: {} };
    const lua = { path: 'counter', mime: 'application/x-ncl-NCLua', src: 'counter.lua', properties: {} };

    scene.receive(target('bg', { state: 'OCCURRING', media: bg, catchUp: true }));
    scene.receive(changeProperties({ path: 'bg', properties: { zIndex: 1 } }));
    scene.receive(target('counter', { state: 'OCCURRING', media: lua, catchUp: true }));
    scene.receive({ kind: 'canvas', path: 'counter', batch: { width: 100, height: 50, ops: [{ op: 'clear' }] } });

    assert.equal(built.length, 2);
    assert.ok(shown.has(built[0].content));
    assert.equal(built[0].content.style.zIndex, '1');
    assert.ok(built[1].calls.includes('draw 1'));
    assert.equal(logs.filter((l) => l.type === 'error').length, 0);

    built[0].paint({ shownAt: 10 });
    built[1].fail(new Error('404'));
    await flush();
    assert.deepEqual(displayReports(reports), []);
    assert.deepEqual(preparationReports(reports), []);
});

test('catchUp skips timed and unrenderable media and leaves already-mounted media untouched', () => {
    const { scene, built, logs } = sceneOnFakes();
    const bg = { path: 'bg', mime: 'image/png', src: 'bg.png', properties: {} };

    scene.receive(target('v', { state: 'OCCURRING', media: video, catchUp: true }));
    scene.receive(target('settings', { state: 'OCCURRING', media: { path: 'settings', mime: 'application/x-ginga-settings', src: '' }, catchUp: true }));
    assert.equal(built.length, 0);
    assert.equal(logs.length, 0);

    scene.receive(target('bg', { state: 'OCCURRING', media: bg, catchUp: true }));
    scene.receive(target('bg', { state: 'OCCURRING', media: bg, catchUp: true }));
    assert.equal(built.length, 1);
    assert.deepEqual(built[0].calls, ['play']);
});
