import { test } from 'node:test';
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';

import { applyProperties, changeAt, missingProperties } from '../src/presentation-properties.js';

const properties = { left: { fraction: 0.1, px: 0 }, top: { fraction: 0, px: 20 },
    width: { fraction: 0.5, px: 0 }, height: { fraction: 1, px: -130 },
    zIndex: 2, visible: true, transparency: 0.3, soundLevel: 1, background: 'navy',
    fontFamily: ['Tiresias', 'sans-serif'], fontSize: 30, fontStyle: 'italic', fontVariant: 'small-caps',
    fontWeight: 'bold', fontColor: '#102030', style: 'css/text.css' };

function textTarget() {
    const target = { css: {}, families: null, src: null };
    return Object.assign(target, {
        set: (name, value) => { target.css[name] = value; },
        family: (families) => { target.families = families; },
        sheet: (src) => { target.src = src; },
    });
}

function el(withVolume = false) {
    const e = { style: {} };
    if (withVolume) e.volume = 1;
    return e;
}

test('a START example puts every property it carries on the content, as received', () => {
    const e = el(true);
    applyProperties(e, properties);
    assert.deepEqual(e, {
        style: {
            left: '10%', top: '20px', width: '50%', height: 'calc(100% - 130px)',
            zIndex: '2', visibility: 'visible', opacity: '0.7', backgroundColor: 'navy',
        },
        volume: 1,
    });
});

test('resolved presentation properties need no defaults', () => {
    assert.deepEqual(missingProperties(properties), []);
});

test('a SET example changes only the property it carries', () => {
    const e = el();
    applyProperties(e, properties);
    applyProperties(e, { top: { fraction: 0.3, px: 0 } });
    assert.equal(e.style.top, '30%');
    assert.equal(e.style.left, '10%');
});

test('geometry is fraction of the screen plus display pixels', () => {
    const e = el();
    applyProperties(e, {
        top: { fraction: 0, px: 10 },
        left: { fraction: 0.25, px: 0 },
        width: { fraction: 0.5, px: 20 },
        height: { fraction: 1, px: -130 },
    });
    assert.equal(e.style.top, '10px');
    assert.equal(e.style.left, '25%');
    assert.equal(e.style.width, 'calc(50% + 20px)');
    assert.equal(e.style.height, 'calc(100% - 130px)');
});

test('zIndex is an integer', () => {
    const e = el();
    applyProperties(e, { zIndex: 5 });
    assert.equal(e.style.zIndex, '5');
});

test('visible toggles visibility, keeping layout', () => {
    const e = el();
    applyProperties(e, { visible: false });
    assert.equal(e.style.visibility, 'hidden');
    applyProperties(e, { visible: true });
    assert.equal(e.style.visibility, 'visible');
});

test('transparency is the inverse of CSS opacity', () => {
    const e = el();
    applyProperties(e, { transparency: 0 });
    assert.equal(e.style.opacity, '1');
    applyProperties(e, { transparency: 0.25 });
    assert.equal(e.style.opacity, '0.75');
    applyProperties(e, { transparency: 1 });
    assert.equal(e.style.opacity, '0');
});

test('soundLevel sets media volume', () => {
    const e = el(true);
    applyProperties(e, { soundLevel: 0.4 });
    assert.equal(e.volume, 0.4);
});

test('soundLevel on a non-media element is a no-op', () => {
    const e = el();
    applyProperties(e, { soundLevel: 0.5 });
    assert.equal('volume' in e, false);
});

test('an unknown property is ignored', () => {
    const e = el();
    applyProperties(e, { fit: 'meet' });
    assert.deepEqual(e.style, {});
});

test('the Text properties go to the text target, typed as CSS, and none lands on the content box', () => {
    const e = el();
    const text = textTarget();
    applyProperties(e, properties, text);
    assert.deepEqual(text.css, { fontSize: '30px', fontStyle: 'italic', fontVariant: 'small-caps', fontWeight: 'bold', color: '#102030' });
    assert.deepEqual(text.families, ['Tiresias', 'sans-serif']);
    assert.equal(text.src, 'css/text.css');
    assert.equal(e.style.color, undefined);
});

test('a content without a text target ignores the Text properties', () => {
    const e = el();
    applyProperties(e, { fontColor: 'red', style: 'a.css', background: 'transparent' });
    assert.deepEqual(e.style, { backgroundColor: 'transparent' });
});

// A.3.14 pp.141–142: a Gradual attribution arrives as one change the Player draws from its start instant (ADR gradual-attribution).
test('a change is drawn where it is at the moment of the frame', () => {
    const slide = { from: { fraction: 0.02, px: 0 }, to: { fraction: 0.51, px: 0 }, startedAt: 10_000, duration: 2 };
    assert.deepEqual(changeAt(slide, 10_000), { fraction: 0.02, px: 0 });
    assert.equal(changeAt(slide, 11_000).fraction.toFixed(3), '0.265');
    assert.deepEqual(changeAt(slide, 15_000), { fraction: 0.51, px: 0 });
    assert.equal(changeAt({ from: '#000000', to: '#ffffff', startedAt: 0, duration: 2 }, 1000), '#808080');
});

test('a change by steps moves in whole steps of each channel', () => {
    const fade = { from: 0, to: 1, startedAt: 0, duration: 2, steps: [0.25] };
    assert.equal(changeAt(fade, 900), 0.25);
    assert.equal(changeAt(fade, 1900), 0.75);
    assert.equal(changeAt(fade, 2000), 1);
    assert.equal(changeAt({ from: '#000000', to: '#ff8000', startedAt: 0, duration: 2, steps: [64 / 255, 0.5, 1] }, 1200), '#804000');
});

test('a plain value after a change takes its place at once', (t) => {
    t.mock.timers.enable({ apis: ['setTimeout', 'Date'], now: 10_000 });
    const e = el();
    applyProperties(e, { left: { from: { fraction: 0, px: 0 }, to: { fraction: 0.5, px: 0 }, startedAt: 9_000, duration: 2 } });
    assert.equal(e.style.left, '25%');
    t.mock.timers.tick(500);
    assert.equal(e.style.left, '37.5%');
    applyProperties(e, { left: { fraction: 0.4, px: 0 } });
    t.mock.timers.tick(1000);
    assert.equal(e.style.left, '40%');
});

test('the Engine\'s change example is drawn in whole steps from its start instant', () => {
    const example = JSON.parse(readFileSync(new URL('../../engine/wire/testdata/change.json', import.meta.url), 'utf8'));
    const share = (at) => changeAt(example, example.startedAt + at).fraction;
    assert.equal(share(400).toFixed(4), '0.0200');
    assert.equal(share(1000).toFixed(4), '0.2650');
    assert.equal(share(2000).toFixed(4), '0.5100');
});
