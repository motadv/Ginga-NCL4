import test from 'node:test';
import assert from 'node:assert/strict';
import { createServer } from 'node:net';
import { mkdtemp, readFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { recordTrace } from '../src/trace.js';

// Stands in for the Engine's Go server, which ends its trace on the request's EOF and still writes the rest; Node's HTTP server would not.
function fakeEngine(t, onRequest) {
    const server = createServer({ allowHalfOpen: true }, (socket) => {
        socket.once('data', (request) => {
            onRequest?.(request.toString().split(' ')[1]);
            socket.write('HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nConnection: close\r\n\r\ngo 1.25 trace\n');
        });
        socket.on('end', () => socket.end('the rest of the trace\n'));
    });
    t.after(() => server.close());
    return new Promise((resolve) => server.listen(0, '127.0.0.1', () => resolve(`http://127.0.0.1:${server.address().port}`)));
}

test('stopping a recording ends the trace and keeps all of it', async (t) => {
    let asked;
    const url = await fakeEngine(t, (path) => { asked = path; });
    const file = join(await mkdtemp(join(tmpdir(), 'trace-')), 'trace.out');
    const recording = await recordTrace(url, file);
    await recording.stop();
    assert.match(asked, /^\/debug\/pprof\/trace\?seconds=\d+$/);
    assert.equal(await readFile(file, 'utf8'), 'go 1.25 trace\nthe rest of the trace\n');
});

test('an Engine without the trace endpoint is named', async () => {
    const file = join(await mkdtemp(join(tmpdir(), 'trace-')), 'trace.out');
    await assert.rejects(recordTrace('http://127.0.0.1:1', file), /the Engine's trace endpoint .* did not answer/);
});
