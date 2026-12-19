import { CONFIG, loadConfig } from './config.js';
import { initMQTT } from './transport.js';
import { createScene } from './scene.js';
import { domRenderers, domSurface } from './renderers.js';
import { emit } from './bus.js';
import { createHeldKeys, nclKey } from './keys.js';
import { reportAutonomousEvents, sceneReport } from './report-events.js';
import { stage, overlay } from './stage.js';
import { useFonts } from './fonts.js';

export function boot({ installPanels } = {}) {
    const scene = createScene({ renderers: domRenderers, surface: domSurface(stage), report: sceneReport });

    installPanels?.(scene);
    reportAutonomousEvents();

    const connect = () => initMQTT((message) => (message.kind === 'fonts' ? useFonts(message.fonts) : scene.receive(message)));
    loadConfig().then(() => {
        document.documentElement.classList.remove('booting');
        if (CONFIG.embedded) {
            document.documentElement.classList.add('embedded');
            overlay.classList.add('hidden');
            connect();
            return;
        }
        overlay.addEventListener('click', () => {
            overlay.classList.add('hidden');
            connect();
        });
    });

    const held = createHeldKeys();
    const report = (key, type, keydownAt) => emit('autonomousEvent', { kind: 'key', key, type, keydownAt });
    window.addEventListener('keydown', (ev) => {
        const keydownAt = performance.timeOrigin + ev.timeStamp;
        const key = nclKey(ev.key);
        if (!key) return;
        ev.preventDefault();
        held.press(key);
        report(key, 'press', keydownAt);
    });
    window.addEventListener('keyup', (ev) => {
        const key = nclKey(ev.key);
        if (!key) return;
        ev.preventDefault();
        if (held.release(key)) report(key, 'release');
    });
    const releaseAll = () => held.releaseAll().forEach((key) => report(key, 'release'));
    window.addEventListener('blur', releaseAll);
    document.addEventListener('visibilitychange', () => { if (document.hidden) releaseAll(); });

    console.log('Player NCL carregado. Aguardando interação do usuário...');
}
