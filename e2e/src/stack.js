import { execFile, spawn } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { promisify } from 'node:util';
import { openTap } from './tap.js';

const execFileAsync = promisify(execFile);

export function stackConfig(repo, overrides = {}) {
    const env = { ...dotEnv(join(repo, '.env')), ...process.env };
    const serviceID = overrides.serviceID || env.SERVICE_ID || 'tv-service-01';
    const servicePrefix = `aop/${serviceID}`;
    const playerURL = `http://localhost:${env.PLAYER_HTTP_PORT || 7855}`;
    const launcherURL = `http://localhost:${overrides.launcherPort || env.LAUNCHER_HTTP_PORT || 7858}`;
    return {
        serviceID,
        servicePrefix,
        brokerURL: `mqtt://localhost:${env.BROKER_MQTT_PORT || 7856}`,
        playerURL,
        launcherURL,
        engineDebugURL: `http://localhost:${env.ENGINE_DEBUG_PORT || 7859}`,
        currentAppTopic: `${servicePrefix}/currentApp`,
        metricsTopic: `${servicePrefix}/metrics`,
        displayPattern: `${servicePrefix}/display/+`,
        displayTopic: (player) => `${servicePrefix}/display/${player}`,
        appPathTopic: (appID) => `${servicePrefix}/${appID}/path`,
        docPrefix: (appID) => `${servicePrefix}/${appID}/doc`,
        playerPageURL: (appID) => `${playerURL}/?${new URLSearchParams({ service_id: serviceID, app_id: appID, bundle_origin: launcherURL })}`,
    };
}

function dotEnv(path) {
    let text;
    try {
        text = readFileSync(path, 'utf8');
    } catch {
        return {};
    }
    const values = {};
    for (const line of text.split('\n')) {
        const match = /^\s*([A-Z_][A-Z0-9_]*)=(.*)$/.exec(line);
        if (match) values[match[1]] = match[2].trim();
    }
    return values;
}

export async function upStack(repo) {
    await exec(join(repo, 'scripts/stack'), ['up', '--build'], repo);
}

// Extra workers share the main broker and Player to avoid duplicate containers, isolating each stack by SERVICE_ID.
export async function startWorkers(repo, baseConfig, count) {
    if (count <= 1) return { configs: [baseConfig], close: async () => {} };
    const network = (await execFileAsync('docker', ['inspect', '-f', '{{range $k,$v := .NetworkSettings.Networks}}{{$k}} {{end}}', 'ncl4-broker'])).stdout.trim().split(/\s+/)[0];
    if (!network) throw new Error('cannot determine the Docker network of ncl4-broker for parallel workers');
    const containers = [];
    const close = async () => {
        if (!containers.length) return;
        const names = containers.splice(0);
        await execFileAsync('docker', ['rm', '-f', ...names]).catch(() => {});
    };
    const configs = [baseConfig];
    try {
        const extras = await Promise.all(Array.from({ length: count - 1 }, async (_, idx) => {
            const n = idx + 1;
            const serviceID = `e2e-w${n}-${process.pid}`;
            const engineName = `ncl4-e2e-engine-${process.pid}-${n}`;
            const launcherName = `ncl4-e2e-launcher-${process.pid}-${n}`;
            containers.push(engineName, launcherName);
            await Promise.all([
                execFileAsync('docker', [
                    'run', '-d', '--rm', '--name', engineName, '--network', network,
                    '-e', 'BROKER_URL=tcp://broker:7856',
                    '-e', `SERVICE_ID=${serviceID}`,
                    '-e', 'NCL_LIFECYCLE=dynamic',
                    '-e', 'NCL_METRICS=1',
                    '-e', 'NCL_PLAYER=expected',
                    'ncl4-engine',
                ]),
                execFileAsync('docker', [
                    'run', '-d', '--rm', '--name', launcherName, '--network', network,
                    '-p', '127.0.0.1::7858',
                    '-e', 'BROKER_URL=tcp://broker:7856',
                    '-e', `SERVICE_ID=${serviceID}`,
                    '-e', `ENGINE_BASE_URL=http://${launcherName}:7858/apps`,
                    '-e', 'APP=',
                    '-v', `${join(repo, 'ncl-applications')}:/apps:ro`,
                    '-v', `${join(repo, 'e2e/bundles')}:/e2e-apps:ro`,
                    'ncl4-launcher',
                ]),
            ]);
            const portOut = (await execFileAsync('docker', ['port', launcherName, '7858/tcp'])).stdout.trim();
            const launcherPort = portOut.split(':').at(-1);
            const workerConfig = stackConfig(repo, { serviceID, launcherPort });
            await waitReady(`${workerConfig.launcherURL}/apps.json`, 15000);
            return workerConfig;
        }));
        configs.push(...extras);
    } catch (err) {
        await close();
        throw err;
    }
    return { configs, close };
}

async function waitReady(url, timeoutMs) {
    const deadline = Date.now() + timeoutMs;
    while (Date.now() < deadline) {
        const res = await fetch(url).catch(() => null);
        if (res?.ok) return;
        await new Promise((resolve) => setTimeout(resolve, 100));
    }
    throw new Error(`worker Launcher at ${url} did not answer within ${timeoutMs} ms`);
}

function exec(command, args, cwd) {
    return new Promise((resolve, reject) => {
        const child = spawn(command, args, { cwd, stdio: 'inherit' });
        child.on('error', reject);
        child.on('exit', (code) => (code === 0 ? resolve() : reject(new Error(`${command} ${args.join(' ')} exited with ${code}`))));
    });
}

export async function checkBundleServed(config, bundle) {
    const url = `${config.launcherURL}/apps/${bundle}/main.ncl`;
    const res = await fetch(url).catch(() => null);
    if (!res?.ok) {
        throw new Error(`the stack does not serve the e2e bundle '${bundle}' (${url}); recreate it with 'docker compose up -d --build launcher'`);
    }
}

export async function readCurrentApp(config) {
    let current = '';
    const tap = await openTap(config.brokerURL, (message) => {
        if (message.topic === config.currentAppTopic) current = message.payload;
    });
    try {
        await tap.subscribe([config.currentAppTopic]);
        await tap.sync();
        return current;
    } finally {
        await tap.close();
    }
}

export async function switchApp(config, app) {
    const route = app ? `/launch/${encodeURIComponent(app)}?restart=true` : '/clear';
    const response = await fetch(config.launcherURL + route, { method: 'POST', signal: AbortSignal.timeout(20000) });
    if (!response.ok) throw new Error(`Launcher ${route}: ${response.status} ${(await response.text()).trim()}`);
    const reply = await response.json();
    if (reply.current !== app || (app && !Number.isFinite(reply.publishedAt))) {
        throw new Error(`Launcher ${route} did not return the app and its publish stamp; rebuild the Launcher`);
    }
    return reply;
}

export async function publishEdit(config, doc, command) {
    const route = '/edit/' + encodeURIComponent(doc);
    const response = await fetch(config.launcherURL + route, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(command),
        signal: AbortSignal.timeout(20000),
    });
    if (!response.ok) throw new Error(`Launcher ${route}: ${response.status} ${(await response.text()).trim()}`);
    const { publishedAt } = await response.json();
    if (!Number.isFinite(publishedAt)) throw new Error(`Launcher ${route} did not return its publish stamp`);
    return publishedAt;
}
