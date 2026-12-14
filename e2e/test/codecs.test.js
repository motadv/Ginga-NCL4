import test from 'node:test';
import assert from 'node:assert/strict';
import { checkCodecs } from '../src/codecs.js';

test('the preflight checks each distinct audio and video type in the bundle', async () => {
    const checked = [];
    await checkCodecs({
        clips: { clip: 'video/mp4', 'panel/clip': 'video/mp4', song: 'audio/mpeg', logo: 'image/png' },
    }, async (type) => {
        checked.push(type);
        return true;
    });
    assert.deepEqual(checked, ['video/mp4', 'audio/mpeg']);
});

test('the preflight stops on a type Chrome cannot play, naming the type and the bundle', async () => {
    const canPlay = async (type) => type !== 'video/x-matroska';
    await assert.rejects(
        checkCodecs({ ok: { song: 'audio/mpeg' }, mkv: { clip: 'video/mp4', other: 'video/x-matroska' } }, canPlay),
        { message: "Chrome cannot play video/x-matroska, used by the bundle 'mkv'" },
    );
});
