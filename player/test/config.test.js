import { test, afterEach } from 'node:test';
import assert from 'node:assert/strict';

import { CONFIG, loadConfig, mediaURL, useBundleLocation } from '../src/config.js';

afterEach(() => {
    CONFIG.bundle_origin = '';
    useBundleLocation('');
});

test('a media src resolves against the app\'s Bundle location, as the Engine reads it', () => {
    useBundleLocation('http://bundles:7855/apps/demo');
    assert.equal(mediaURL('media/clip.mp4'), 'http://bundles:7855/apps/demo/media/clip.mp4');
    assert.equal(mediaURL('../shared/a.png'), 'http://bundles:7855/apps/shared/a.png');
    assert.equal(mediaURL('https://cdn.example/x.png'), 'https://cdn.example/x.png', 'an absolute src stays');
});

test('bundle_origin rewrites the origin of the Bundle location the browser cannot resolve', () => {
    CONFIG.bundle_origin = 'http://localhost:7858';
    useBundleLocation('http://bundles:7855/apps/demo/');
    assert.equal(mediaURL('fonts/t.ttf'), 'http://localhost:7858/apps/demo/fonts/t.ttf');
});

test('embedded comes only from a true in config.json', async () => {
    const original = globalThis.fetch;
    try {
        for (const [file, want] of [[{ embedded: true }, true], [{ embedded: 'true' }, false], [{}, false]]) {
            globalThis.fetch = async () => ({ ok: true, json: async () => file });
            await loadConfig();
            assert.equal(CONFIG.embedded, want, JSON.stringify(file));
        }
    } finally {
        globalThis.fetch = original;
        CONFIG.embedded = false;
    }
});
