import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { displayRecord } from '../src/display.js';

const example = JSON.parse(readFileSync(new URL('../../engine/wire/testdata/display.json', import.meta.url), 'utf8'));

test('a Display record names the Player and its stage in whole pixels, as the example', () => {
    assert.deepEqual(displayRecord('player-1', { clientWidth: 1280, clientHeight: 720 }), example);
    assert.deepEqual(displayRecord('p', { clientWidth: 1279.6, clientHeight: 0 }), { id: 'p', screen: { width: 1280, height: 0 } });
});
