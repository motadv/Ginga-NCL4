import { createWriteStream } from 'node:fs';
import { finished } from 'node:stream/promises';
import http from 'node:http';

// The longest a recording runs if the harness dies before stopping it.
const MAX_SECONDS = 1800;

export function recordTrace(engineDebugURL, file) {
    const url = `${engineDebugURL}/debug/pprof/trace?seconds=${MAX_SECONDS}`;
    return new Promise((resolve, reject) => {
        const req = http.get(url, (res) => {
            if (res.statusCode !== 200) {
                res.resume();
                reject(new Error(`the Engine's trace endpoint ${url} answered ${res.statusCode}`));
                return;
            }
            const written = finished(res.pipe(createWriteStream(file)));
            resolve({
                // Half-closing, not aborting: the Engine ends its trace on the request's EOF and still sends all of it.
                stop: async () => {
                    req.socket.end();
                    await written;
                },
            });
        });
        req.on('error', (err) => reject(new Error(`the Engine's trace endpoint ${url} did not answer (${err.message}); is the Engine up with NCL_METRICS=1 and its port published? 'docker compose up -d --build engine'`)));
    });
}
