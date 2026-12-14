import { test } from 'node:test';
import assert from 'node:assert/strict';

import { applyProperties, missingProperties } from '../src/presentation-properties.js';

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
