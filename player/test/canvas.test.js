import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { createCanvases } from '../src/canvas.js';

const example = JSON.parse(readFileSync(new URL('../../engine/wire/testdata/canvas.json', import.meta.url), 'utf8'));

function fakeCanvas(width, height) {
    const calls = [];
    const state = {
        measureText: (text) => ({ width: 10 * text.length }),
        getImageData: (x, y) => ({ data: [x, y, 3, 4] }),
    };
    const ctx = new Proxy(state, {
        get: (target, name) => (name in target ? target[name] : (...args) => { calls.push([name, ...args]); return ctx; }),
        set: (target, name, value) => { calls.push([`${String(name)}=`, value]); target[name] = value; return true; },
    });
    return { width, height, calls, getContext: () => ctx };
}

function onFakes(io) {
    const made = [];
    const canvases = createCanvases((w, h) => { const c = fakeCanvas(w, h); made.push(c); return c; }, io);
    return { canvases, made };
}

test('the first batch makes the main canvas at the batch size, and an offscreen one at its new', () => {
    const { canvases, made } = onFakes();
    const shown = canvases.draw(example);
    assert.deepEqual(made.map((c) => [c.width, c.height]), [[300, 100], [40, 20], [300, 100]]);
    assert.equal(shown, made[2], 'what is shown is the main canvas\'s copy');
    assert.equal(canvases.draw({ ...example, ops: [] }), shown, 'a later batch keeps the main canvas');
});

test('a flush shows the main canvas by copying it, so drawing a read sends stays unshown until then (ADR nclua)', async () => {
    const { canvases, made } = onFakes();
    const shown = canvases.draw({ width: 10, height: 10, ops: [] });
    const copies = () => shown.calls.filter((c) => c[0] === 'drawImage').length;
    assert.equal(copies(), 1);
    await canvases.read({ width: 10, height: 10, ops: [{ canvas: 0, op: 'drawRect', args: ['fill', 0, 0, 5, 5] }], canvas: 0, op: 'pixel', args: [1, 1] });
    assert.ok(made[0].calls.some((c) => c[0] === 'fillRect'), 'the read\'s drawing is applied');
    assert.equal(copies(), 1, 'and not shown');
    canvases.draw({ width: 10, height: 10, ops: [{ canvas: 0, op: 'drawRect', args: ['fill', 0, 0, 5, 5] }], applied: 1 });
    assert.equal(copies(), 2, 'the next flush shows it');
    assert.equal(made[0].calls.filter((c) => c[0] === 'fillRect').length, 1, 'without drawing again the op the read applied');
});

test('measureText answers the text box in the font set, in whole pixels (D.4.6 p.381)', async () => {
    const { canvases, made } = onFakes();
    const answer = await canvases.read({ width: 10, height: 10, ops: [{ canvas: 0, op: 'attrFont', args: ['Tiresias', 20, ''] }], canvas: 0, op: 'measureText', args: ['Hello'] });
    assert.deepEqual(answer, { values: [50, 20] });
    assert.ok(made[0].calls.some((c) => c[0] === 'font=' && c[1].startsWith('20px "Tiresias"')), 'measured in the font set');
});

test('pixel answers the colour at x, y', async () => {
    const { canvases } = onFakes();
    assert.deepEqual(await canvases.read({ width: 10, height: 10, ops: [], canvas: 0, op: 'pixel', args: [7, 8] }), { values: [7, 8, 3, 4] });
});

test('new makes the numbered canvas from the image, its size the image\'s (D.4.3 p.365)', async () => {
    const image = { width: 64, height: 32 };
    const { canvases, made } = onFakes({ loadImage: async (src) => (src === 'shared/image-1.png' ? image : Promise.reject(new Error('not found'))) });
    assert.deepEqual(await canvases.read({ width: 10, height: 10, ops: [], canvas: 1, op: 'new', args: ['shared/image-1.png'] }), { values: [64, 32] });
    const img = made.find((c) => c.width === 64);
    assert.deepEqual(img.calls.find((c) => c[0] === 'drawImage'), ['drawImage', image, 0, 0]);
    canvases.draw({ width: 10, height: 10, ops: [{ canvas: 0, op: 'compose', args: [0, 0, 1, 0, 0, 64, 32] }] });
    assert.ok(made[0].calls.some((c) => c[0] === 'drawImage' && c[1] === img), 'the image canvas composes like any other');
    const missing = await canvases.read({ width: 10, height: 10, ops: [], canvas: 2, op: 'new', args: ['nope.png'] });
    assert.match(missing.error, /nope\.png/);
});

test('dump hands the canvas to be kept under its path (D.4.5 p.377)', async () => {
    const dumped = [];
    const { canvases, made } = onFakes({ dump: async (...args) => { dumped.push(args); } });
    assert.deepEqual(await canvases.read({ width: 10, height: 10, ops: [], canvas: 0, op: 'dump', args: ['a.png', 'png', 0.75, false] }), { values: [true] });
    assert.deepEqual(dumped, [[made[0], 'a.png', 'png', 0.75, false]]);
});

test('a primitive draws in the colour set before it, inside the clip', () => {
    const { canvases, made } = onFakes();
    canvases.draw(example);
    const calls = made[0].calls;
    const fill = calls.findIndex((c) => c[0] === 'fillRect');
    assert.deepEqual(calls[fill], ['fillRect', 0, 0, 300, 100]);
    assert.ok(calls.slice(0, fill).some((c) => c[0] === 'fillStyle=' && c[1] === 'rgba(255, 0, 0, 1)'), 'red was set first');
    assert.ok(calls.slice(0, fill).some((c) => c[0] === 'rect' && c.slice(1).join() === '0,0,300,100'), 'the clip is the whole canvas');
});

test('compose draws the src canvas region at x, y', () => {
    const { canvases, made } = onFakes();
    canvases.draw(example);
    const draw = made[0].calls.find((c) => c[0] === 'drawImage');
    assert.equal(draw[1], made[1], 'the offscreen canvas is the src');
    assert.deepEqual(draw.slice(2, 6), [0, 0, 40, 20]);
    assert.ok(made[0].calls.some((c) => c[0] === 'translate' && c[1] === 30 && c[2] === 20), 'centred on the 40 x 20 box at 10, 10');
});

test('compose of a canvas this renderer never saw draws nothing', () => {
    const { canvases, made } = onFakes();
    canvases.draw({ width: 10, height: 10, ops: [{ canvas: 0, op: 'compose', args: [0, 0, 7, 0, 0, 5, 5] }] });
    assert.equal(made[0].calls.some((c) => c[0] === 'drawImage'), false);
});

test('clear fills the area with the colour, replacing what was there', () => {
    const { canvases, made } = onFakes();
    canvases.draw({ width: 10, height: 10, ops: [
        { canvas: 0, op: 'attrColor', args: [0, 0, 255, 128] },
        { canvas: 0, op: 'clear', args: [1, 2, 3, 4] },
    ] });
    const names = made[0].calls.map((c) => c[0]);
    assert.ok(names.indexOf('clearRect') < names.lastIndexOf('fillRect'));
    assert.deepEqual(made[0].calls.find((c) => c[0] === 'clearRect'), ['clearRect', 1, 2, 3, 4]);
});

test('drawText places the top-left of the text box at x, y in the font set', () => {
    const { canvases, made } = onFakes();
    canvases.draw({ width: 10, height: 10, ops: [
        { canvas: 0, op: 'attrFont', args: ['Tiresias', 20, 'bold-italic'] },
        { canvas: 0, op: 'drawText', args: [4, 5, 'hi'] },
    ] });
    const calls = made[0].calls;
    assert.ok(calls.some((c) => c[0] === 'font=' && c[1] === 'italic bold 20px "Tiresias", "Noto Sans", sans-serif'));
    assert.ok(calls.some((c) => c[0] === 'textBaseline=' && c[1] === 'top'));
    assert.deepEqual(calls.find((c) => c[0] === 'fillText'), ['fillText', 'hi', 4, 5]);
});

test('justify spreads the spaces of a line the width broke, and leaves the last line as left', () => {
    const { canvases, made } = onFakes();
    canvases.draw({ width: 100, height: 100, ops: [
        { canvas: 0, op: 'attrFont', args: ['', 10, ''] },
        { canvas: 0, op: 'drawTextRect', args: [0, 0, 50, 100, 'aa bb cc', 'justify'] },
    ] });
    const texts = made[0].calls.filter((c) => c[0] === 'fillText').map((c) => c.slice(1));
    assert.deepEqual(texts, [['aa', 0, 0], ['bb', 30, 0], ['cc', 0, 10]], '"aa bb" fills the 50 px, and the last line "cc" stays left');
});
