import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { build } from 'esbuild';

const src = fileURLToPath(new URL('../src/', import.meta.url));
const allowed = {
    'boot.js': ['config.js', 'transport.js', 'scene.js', 'renderers.js', 'bus.js', 'keys.js', 'report-events.js', 'stage.js', 'fonts.js'],
    'bus.js': [],
    'canvas.js': ['fonts.js'],
    'config.js': ['bus.js'],
    'debug-ui.js': ['bus.js', 'stage.js', 'presentation-properties.js'],
    'debug.js': ['boot.js', 'debug-ui.js'],
    'display.js': [],
    'fonts.js': ['config.js'],
    'highlight.js': [],
    'keys.js': [],
    'main.js': ['boot.js'],
    'presentation-properties.js': [],
    'renderers.js': ['config.js', 'canvas.js', 'fonts.js'],
    'report-events.js': ['bus.js', 'transport.js'],
    'scene.js': ['presentation-properties.js', 'highlight.js'],
    'stage.js': [],
    'transport.js': ['mqtt', 'config.js', 'transport/topics.js', 'bus.js', 'transport/wire.js', 'transport/reports.js', 'display.js', 'stage.js'],
    'transport/reports.js': ['transport/topics.js'],
    'transport/topics.js': ['config.js'],
    'transport/wire.js': [],
};

test('the Player import allowlist confines MQTT and topic strings to transport (#522, #451)', async () => {
    const files = readdirSync(src, { recursive: true }).filter((name) => name.endsWith('.js'));
    const { metafile } = await build({ absWorkingDir: src, entryPoints: files, outdir: '/tmp/ncl-player-structure',
        bundle: true, packages: 'external', write: false, metafile: true, logLevel: 'silent' });
    for (const [file, input] of Object.entries(metafile.inputs)) {
        assert.ok(Object.hasOwn(allowed, file), `add an explicit import row for ${file}`);
        for (const dependency of input.imports) {
            assert.ok(allowed[file].includes(dependency.path), `${file} may not import ${dependency.path}`);
        }
        if (file === 'transport.js' || file.startsWith('transport/')) continue;
        const source = readFileSync(`${src}/${file}`, 'utf8');
        assert.doesNotMatch(source, /aop\/|(?:presentationEvent|preparationEvent|attributionEvent|selectionEvent)\/|%2F/,
            `${file} knows a wire topic outside transport`);
    }
});
