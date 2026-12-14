import test from 'node:test';
import assert from 'node:assert/strict';
import { browserKey, NCL_KEYS } from '../src/keys.js';
import { nclKey } from '../../player/src/keys.js';

test("every NCL key the harness presses comes out of the Player's key table as that key", () => {
    for (const key of NCL_KEYS) assert.equal(nclKey(browserKey(key)), key, key);
});

test('the harness presses the cursor keys, ENTER, BACK, the colour keys and the digits', () => {
    assert.deepEqual([...NCL_KEYS].sort(), [
        '0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
        'BACK', 'BLUE', 'CURSOR_DOWN', 'CURSOR_LEFT', 'CURSOR_RIGHT', 'CURSOR_UP', 'ENTER', 'GREEN', 'RED', 'YELLOW',
    ]);
});

test('a key name the Player has no browser key for is refused', () => {
    assert.throws(() => browserKey('INFO'), /no browser key for the NCL key 'INFO'/);
});
