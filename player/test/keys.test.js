import { test } from 'node:test';
import assert from 'node:assert/strict';

import { createHeldKeys, nclKey } from '../src/keys.js';

test('cursor keys, OK and Back map to their NCL key names', () => {
    assert.equal(nclKey('ArrowUp'), 'CURSOR_UP');
    assert.equal(nclKey('ArrowDown'), 'CURSOR_DOWN');
    assert.equal(nclKey('ArrowLeft'), 'CURSOR_LEFT');
    assert.equal(nclKey('ArrowRight'), 'CURSOR_RIGHT');
    assert.equal(nclKey('Enter'), 'ENTER');
    assert.equal(nclKey('Backspace'), 'BACK');
});

test('remote colour keys and their keyboard stand-ins map to the colour names', () => {
    assert.deepEqual(['ColorF0Red', 'ColorF1Green', 'ColorF2Yellow', 'ColorF3Blue'].map(nclKey),
        ['RED', 'GREEN', 'YELLOW', 'BLUE']);
    assert.deepEqual(['F1', 'F2', 'F3', 'F4'].map(nclKey), ['RED', 'GREEN', 'YELLOW', 'BLUE']);
});

test('a slide clicker\'s PageUp and PageDown map to the left and right cursor keys', () => {
    assert.equal(nclKey('PageUp'), 'CURSOR_LEFT');
    assert.equal(nclKey('PageDown'), 'CURSOR_RIGHT');
});

test('digits keep their own name', () => {
    assert.equal(nclKey('0'), '0');
    assert.equal(nclKey('7'), '7');
});

test('a key with no NCL name maps to nothing', () => {
    assert.equal(nclKey('Shift'), null);
    assert.equal(nclKey('x'), null);
});

test('a held key repeats as presses and is released once', () => {
    const keys = createHeldKeys();
    keys.press('ENTER');
    keys.press('ENTER');
    assert.equal(keys.release('ENTER'), true);
    assert.equal(keys.release('ENTER'), false);
});

test('losing the keyboard releases every key still held', () => {
    const keys = createHeldKeys();
    keys.press('CURSOR_UP');
    keys.press('RED');
    keys.release('RED');
    keys.press('BACK');
    assert.deepEqual(keys.releaseAll(), ['CURSOR_UP', 'BACK']);
    assert.deepEqual(keys.releaseAll(), []);
});
