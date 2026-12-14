import { spawn } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

export function stackConfig(repo) {
    const env = { ...dotEnv(join(repo, '.env')), ...process.env };
    const serviceID = env.SERVICE_ID || 'tv-service-01';
    const servicePrefix = `aop/${serviceID}`;
    const playerURL = `http://localhost:${env.PLAYER_HTTP_PORT || 7855}`;
    const launcherURL = `http://localhost:${env.LAUNCHER_HTTP_PORT || 7858}`;
    return {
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
