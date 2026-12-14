import { on } from './bus.js';
import { stage } from './stage.js';
import { applyProperties, GEOMETRY } from './presentation-properties.js';

const el = (id) => document.getElementById(id);

function installStatus() {
    const badge = el('connection-status');
    if (!badge) return;
    on('status', ({ text, className }) => {
        badge.textContent = text;
        badge.className = '';
        badge.classList.add(className);
    });
}

function installMonitor() {
    const logs = el('logs');
    if (!logs) return;

    function entry(type, topic, msg) {
        const div = document.createElement('div');
        div.className = `log-entry ${type}`;
        const time = new Date().toLocaleTimeString();
        let html = `<span class="log-time">[${time}]</span>`;
        if (topic) html += `<span class="log-topic">${topic}</span>`;
        html += `<span>${msg}</span>`;
        div.innerHTML = html;
        logs.prepend(div);
    }

    on('log', ({ type, msg, topic }) => entry(type, topic || '', msg));
    on('wire-in', ({ topic, payload }) =>
        entry('wire-in', `▼ ${topic}`, preview(payload)));
    on('wire-out', ({ topic, payload }) =>
        entry('wire-out', `▲ ${topic}`, preview(payload)));
}

function preview(payload) {
    if (payload === null || payload === undefined) return '<em>(cleared)</em>';
    try {
        return `<code>${escapeHtml(JSON.stringify(payload))}</code>`;
    } catch {
        return String(payload);
    }
}

function escapeHtml(s) {
    return String(s).replace(/[&<>]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c]));
}

function installSceneInspector(scene) {
    const tree = el('scene-tree');
    if (!tree) return;

    let boxesLayer = null;
    let boxesOn = false;

    const toggle = el('scene-boxes-toggle');
    if (toggle) {
        toggle.addEventListener('click', () => {
            boxesOn = !boxesOn;
            toggle.classList.toggle('active', boxesOn);
            render();
        });
    }

    function ensureLayer() {
        if (boxesLayer) return boxesLayer;
        boxesLayer = document.createElement('div');
        boxesLayer.id = 'scene-boxes';
        boxesLayer.style.position = 'absolute';
        boxesLayer.style.inset = '0';
        boxesLayer.style.pointerEvents = 'none';
        boxesLayer.style.zIndex = '9000';
        stage.appendChild(boxesLayer);
        return boxesLayer;
    }

    function render() {
        const items = scene.view();
        tree.innerHTML = items.length
            ? ''
            : '<div class="scene-empty">Nenhum componente apresentado</div>';
        for (const it of items) {
            const row = document.createElement('div');
            row.className = 'scene-node';
            const playhead = it.playhead != null ? ` · ${it.playhead.toFixed(1)}s` : '';
            const properties = Object.entries(it.properties)
                .map(([name, value]) => `${name}=${JSON.stringify(value)}`)
                .join(' ');
            row.innerHTML =
                `<span class="scene-id">${escapeHtml(it.path)}</span>` +
                `<span class="scene-meta">${escapeHtml(it.mime || '?')} · ${it.state}${playhead}</span>` +
                `<div class="scene-props">${escapeHtml(properties)}</div>`;
            tree.appendChild(row);
        }
        renderBoxes(items);
    }

    function renderBoxes(items) {
        if (!boxesOn) {
            if (boxesLayer) boxesLayer.innerHTML = '';
            return;
        }
        const layer = ensureLayer();
        layer.innerHTML = '';
        for (const it of items) {
            const geometry = Object.fromEntries(Object.entries(it.properties)
                .filter(([name]) => GEOMETRY.includes(name)));
            const box = document.createElement('div');
            box.style.position = 'absolute';
            box.style.left = '0';
            box.style.top = '0';
            box.style.width = '100%';
            box.style.height = '100%';
            applyProperties(box, geometry);
            box.style.border = '1px dashed #17a2b8';
            box.style.boxSizing = 'border-box';
            box.style.font = '11px monospace';
            box.style.color = '#17a2b8';
            box.innerHTML = `<span style="background:#000a;padding:1px 3px">${escapeHtml(it.path)}</span>`;
            layer.appendChild(box);
        }
    }

    on('scene-change', render);
    (function tick() {
        if (scene.view().some((it) => it.playhead != null)) render();
        requestAnimationFrame(tick);
    })();
    render();
}

function installEventTap() {
    const tap = el('event-tap');
    if (!tap) return;
    on('autonomousEvent', (e) => {
        const div = document.createElement('div');
        div.className = 'tap-entry';
        const time = new Date().toLocaleTimeString();
        const detail = e.kind === 'preparation' ? ` ${e.transition}`
            : e.kind === 'selection' ? ` ${e.key}`
            : e.kind === 'displayBegan' ? ` START ${e.occurrence}` : '';
        div.innerHTML = `<span class="log-time">[${time}]</span> <strong>${e.kind}</strong> ${escapeHtml(e.path)}${detail}`;
        tap.prepend(div);
    });
}

export function installDebugPanels(scene) {
    installStatus();
    installMonitor();
    installSceneInspector(scene);
    installEventTap();
}
