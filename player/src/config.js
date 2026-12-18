import { emit } from './bus.js';

function addLog(type, msg) { emit('log', { type, msg }); }

export const playerID = `player-${Math.random().toString(16).slice(2, 10)}`;

export const CONFIG = {
    service_id: 'tv-service-01',
    app_id: 'app-video-01',
    broker_ws_url: '',
    bundle_origin: '',
    // A layer over a platform's video: no start overlay, a transparent stage. Read from config.json only.
    embedded: false,
};

const CONFIG_KEYS = ['service_id', 'app_id', 'broker_ws_url', 'bundle_origin'];

function queryOverrides() {
    const overrides = {};
    try {
        const params = new URLSearchParams(window.location.search);
        for (const key of CONFIG_KEYS) {
            const value = params.get(key);
            if (value) overrides[key] = value;
        }
    } catch (e) {
    }
    return overrides;
}

export async function loadConfig() {
    try {
        const res = await fetch('./config.json', { cache: 'no-store' });
        if (res.ok) {
            const fromFile = await res.json();
            for (const key of CONFIG_KEYS) {
                if (fromFile[key] != null) CONFIG[key] = fromFile[key];
            }
            CONFIG.embedded = fromFile.embedded === true;
        }
    } catch (e) {
        addLog('error', `Falha ao carregar ./config.json: ${e.message}. Usando defaults.`);
    }

    Object.assign(CONFIG, queryOverrides());

    addLog('system', `Config: service_id=${CONFIG.service_id} app_id=${CONFIG.app_id} bundle_origin=${CONFIG.bundle_origin} player=${playerID}`);
}

let bundleLocation = '';

export function useBundleLocation(location) {
    bundleLocation = location ? withBundleOrigin(new URL(location.replace(/\/*$/, '/'), globalThis.location?.href)) : '';
}

function withBundleOrigin(url) {
    if (CONFIG.bundle_origin) {
        const origin = new URL(CONFIG.bundle_origin);
        url.protocol = origin.protocol;
        url.host = origin.host;
    }
    return url.href;
}

export function mediaURL(src) {
    if (!src || !bundleLocation) return src;
    return new URL(src, bundleLocation).href;
}
