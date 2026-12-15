import { chromium } from 'playwright-core';
import { openControl } from './control.js';
import { browserKey } from './keys.js';
import { observeStage, probeStage } from './page.js';

const CONNECT_TIMEOUT_MS = 10000;
const WATCHED_APP_PARAM = 'e2e_app';
// The Player's 1280×720 frame and the control panel, at least 720 tall, side by side, under Chrome's toolbar.
const WATCH_WINDOW = '1860,860';
const TONE_GAIN = 1e-5;
const TONE_START_TIMEOUT_MS = 5000;
const TONE_START_ATTEMPTS = 3;

export async function launchChrome({ watch = false } = {}) {
    const browser = await chromium.launch({
        channel: 'chrome',
        headless: !watch,
        handleSIGINT: !watch,
        handleSIGTERM: !watch,
        args: ['--autoplay-policy=no-user-gesture-required', '--class=ncl4-e2e', ...(watch ? [`--window-size=${WATCH_WINDOW}`, '--disable-features=Translate'] : [])],
    }).catch((err) => {
        throw new Error(`cannot launch the system's Google Chrome (install google-chrome): ${err.message.split('\n')[0]}`);
    });
    const tone = keepTone(async () => (await browser.newContext()).newPage());
    // Unwatched Chrome is headless, so the tone plays from a page of its own; watch plays it from the watch window.
    if (!watch) await closingOnFailure(() => browser.close(), tone.ensure);
    let openWatchedPlayer;
    return {
        codecPage: async () => {
            const page = await browser.newPage();
            return {
                canPlay: (type) => page.evaluate((t) => document.createElement(t.split('/')[0]).canPlayType(t) !== '', type),
                hasFont: (family) => page.evaluate(installedFont, family),
                close: () => page.close(),
            };
        },
        ensureTone: tone.ensure,
        openPlayer: (url, options) => (watch ? openWatchedPlayer(url, options) : openPlayer(browser, url, options)),
        openControl: () => openControl(browser, {
            onPage: async (page) => {
                tone.use(page);
                openWatchedPlayer = await playerFrame(page);
            },
        }),
        close: () => browser.close(),
    };
}

// A face the browser lacks falls back to the generic one, so text measures the same in both.
function installedFont(family) {
    const context = document.createElement('canvas').getContext('2d');
    const width = (font) => { context.font = `40px ${font}`; return context.measureText('mmmmmmmmmmlli').width; };
    return ['monospace', 'serif'].some((generic) => width(`"${family}", ${generic}`) !== width(generic));
}

function keepTone(openPage) {
    let page = null;
    let reused = false;
    let lastTime = -1;
    let pending;
    const plays = async () => {
        const current = await page.evaluate(toneTime, lastTime).catch(() => null);
        if (current === null) return false;
        lastTime = current;
        return true;
    };
    const ensure = async () => {
        if (reused && (!page || page.isClosed())) return false;
        if (page && !page.isClosed() && (await plays())) return false;
        for (let attempt = 1; ; attempt++) {
            try {
                if (!page || page.isClosed()) page = await openPage();
                const from = await page.evaluate(startTone, TONE_GAIN);
                await page.waitForFunction((t) => window.__e2eTone.currentTime >= t + 1, from, { timeout: TONE_START_TIMEOUT_MS });
                lastTime = await page.evaluate(() => window.__e2eTone.currentTime);
                return true;
            } catch (err) {
                if (attempt === TONE_START_ATTEMPTS) throw new Error(`Chrome cannot play the keep-awake tone: ${err.message.split('\n')[0]}`);
            }
        }
    };
    return {
        use: (shared) => {
            page = shared;
            reused = true;
            lastTime = -1;
        },
        ensure: () => (pending ??= ensure().finally(() => { pending = undefined; })),
    };
}

async function startTone(gain) {
    if (window.__e2eTone && window.__e2eTone.state !== 'closed') await window.__e2eTone.close();
    const audio = new AudioContext();
    const oscillator = new OscillatorNode(audio);
    oscillator.connect(new GainNode(audio, { gain })).connect(audio.destination);
    oscillator.start();
    await audio.resume();
    window.__e2eTone = audio;
    return audio.currentTime;
}

async function toneTime(previous) {
    const audio = window.__e2eTone;
    if (audio?.state !== 'running') return null;
    const from = audio.currentTime;
    if (previous >= 0 && from > previous) return from;
    await new Promise((resolve) => setTimeout(resolve, 100));
    return audio.currentTime > from ? audio.currentTime : null;
}

async function closingOnFailure(close, work) {
    try {
        return await work();
    } catch (err) {
        await close();
        throw err;
    }
}

async function openPlayer(browser, url, { app, title, onStage, onPlayer, onConsole }) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 720 }, reducedMotion: 'reduce' });
    const page = await context.newPage();
    return closingOnFailure(() => context.close(), async () => {
        await context.route('**/favicon.ico', (route) => route.fulfill({ status: 204 }));
        await context.exposeBinding('__e2eStage', (_source, change) => onStage(change));
        await context.exposeBinding('__e2ePlayer', (_source, entry) => onPlayer(entry));
        await context.addInitScript(installObserver, { app, title });
        await context.addInitScript({ content: `(${observeStage})(${probeStage});` });
        page.on('console', (msg) => onConsole({ level: msg.type(), text: msg.text(), location: sourceLocation(msg.location()) }));
        page.on('pageerror', (err) => onConsole({ level: 'error', text: err.stack ?? err.message }));
        return connectPlayer(page, page.mainFrame(), url, () => context.close());
    });
}

// Watch plays each Player in the watch window's frame, beside the control panel, since a window manager may stack two windows.
async function playerFrame(page) {
    const quiet = { onStage: () => {}, onPlayer: () => {}, onConsole: () => {} };
    let player = quiet;
    await page.exposeBinding('__e2eStage', (_source, change) => player.onStage(change));
    await page.exposeBinding('__e2ePlayer', (_source, entry) => player.onPlayer(entry));
    await page.addInitScript(installObserver, { appParam: WATCHED_APP_PARAM });
    await page.addInitScript({ content: `(${observeStage})(${probeStage});` });
    page.on('console', (msg) => {
        const location = sourceLocation(msg.location());
        if (location?.startsWith('http')) player.onConsole({ level: msg.type(), text: msg.text(), location });
    });
    page.on('pageerror', (err) => player.onConsole({ level: 'error', text: err.stack ?? err.message }));
    return async (url, { app, onStage, onPlayer, onConsole }) => {
        const frame = page.frame({ name: 'player' });
        const close = async () => {
            player = quiet;
            await frame.goto('about:blank').catch(() => {});
        };
        player = { onStage, onPlayer, onConsole };
        const framed = new URL(url);
        framed.searchParams.set(WATCHED_APP_PARAM, app);
        return closingOnFailure(close, () => connectPlayer(page, frame, framed.href, close));
    };
}

async function connectPlayer(page, frame, url, close) {
    await frame.goto(url);
    await frame.click('#overlay');
    const ready = await frame.waitForFunction(() => document.getElementById('stage').dataset.mqttReady, undefined, { timeout: CONNECT_TIMEOUT_MS }).catch(() => {
        throw new Error(`the Player at ${url} did not connect to the broker within ${CONNECT_TIMEOUT_MS} ms`);
    });
    await frame.waitForFunction(() => getComputedStyle(document.getElementById('overlay')).opacity === '0');
    const framed = frame !== page.mainFrame();
    return {
        id: await ready.jsonValue(),
        press: async (key) => {
            // A click on the control panel takes the keyboard focus from the Player's frame.
            if (framed) await frame.evaluate(() => window.focus());
            await page.keyboard.press(browserKey(key));
        },
        probe: () => frame.evaluate(() => window.__e2eProbeStage()),
        pixels: async (points) => {
            const image = await frame.locator('#stage').screenshot({
                scale: 'css',
                style: '#scenario-title { visibility: hidden !important; }',
                timeout: 2000,
            });
            const at = performance.timeOrigin + performance.now();
            return { at, pixels: await frame.evaluate(readPixels, { png: image.toString('base64'), points }) };
        },
        capture: (path) => page.screenshot({ path }),
        close,
    };
}

async function readPixels({ png, points }) {
    const bitmap = await createImageBitmap(new Blob([Uint8Array.from(atob(png), (char) => char.charCodeAt(0))], { type: 'image/png' }));
    const { width, height } = bitmap;
    const context = new OffscreenCanvas(width, height).getContext('2d', { willReadFrequently: true });
    context.drawImage(bitmap, 0, 0);
    bitmap.close();
    return Object.fromEntries(points.map((point) => {
        const [x, y] = point.split(',').map(Number);
        if (x >= width || y >= height) return [point, null];
        const { data } = context.getImageData(x, y, 1, 1);
        return [point, '#' + Array.from(data.slice(0, 3), (channel) => channel.toString(16).padStart(2, '0')).join('')];
    }));
}

function installObserver({ app, title, appParam }) {
    // The watch window's Player frame names its app in its URL; any other frame is not a Player.
    if (window !== window.top) app = appParam && new URLSearchParams(location.search).get(appParam);
    if (!app) return;
    window.__nclPlayerObserver = { app, record: (entry) => window.__e2ePlayer(entry) };
    if (!title) return;
    document.addEventListener('DOMContentLoaded', () => {
        const overlay = document.createElement('div');
        overlay.id = 'scenario-title';
        overlay.textContent = title;
        Object.assign(overlay.style, {
            position: 'fixed', inset: '0 0 auto', zIndex: '9998', pointerEvents: 'none',
            display: 'grid', placeItems: 'center', height: '5vh', background: '#000b',
            color: 'white', font: '20px sans-serif',
        });
        document.body.append(overlay);
    });
}

function sourceLocation({ url, lineNumber, columnNumber }) {
    return url ? `${url}:${lineNumber + 1}:${columnNumber + 1}` : undefined;
}
