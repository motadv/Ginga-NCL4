import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { familyOf, fontsLoaded, useFonts } from '../src/fonts.js';

const example = JSON.parse(readFileSync(new URL('../../engine/wire/testdata/reaction.json', import.meta.url), 'utf8')).published.find((p) => p.topic.endsWith('/head')).payload.fonts;

function fakeFaces() {
    const set = new Set();
    return { set, add: (f) => set.add(f), delete: (f) => set.delete(f) };
}

test('a face names its <fontBase> family without case or whitespace (A.3.7 p.124)', () => {
    useFonts([{ family: 'Gill Sans', src: 'gill.ttf', style: 'normal', weight: 'normal' }], { faces: fakeFaces(), makeFace: () => ({ load: async () => {} }) });
    assert.equal(familyOf('gillSans'), 'Gill Sans');
    assert.equal(familyOf('Arial'), 'Arial', 'an unknown face is left as named');
});

test('each face is loaded from its src, one that fails ignored, and the next <fontBase> replaces them', async () => {
    const faces = fakeFaces();
    const made = [];
    const makeFace = (font) => {
        const face = { font, load: () => (font.src === 'missing.ttf' ? Promise.reject(new Error('404')) : Promise.resolve()) };
        made.push(face);
        return face;
    };
    useFonts([...example, { family: 'Gone', src: 'missing.ttf', style: 'normal', weight: 'normal' }], { faces, makeFace });
    await fontsLoaded();
    assert.deepEqual([...faces.set].map((f) => f.font.family), ['Tiresias', 'Gone']);
    assert.equal(made[0].font.weight, 'bold');
    useFonts([], { faces, makeFace });
    assert.equal(faces.set.size, 0);
    assert.equal(familyOf('tiresias'), 'tiresias');
});
