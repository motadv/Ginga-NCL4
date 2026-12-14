import mqtt from 'mqtt';

import { CONFIG, playerID, useBundleLocation } from './config.js';
import { docPrefix, appTopicWildcard, currentAppTopic, appPathTopic, displayTopic } from './transport/topics.js';
import { emit } from './bus.js';
import { createWire } from './transport/wire.js';
import { createReporter } from './transport/reports.js';
import { displayRecord } from './display.js';
import { stage } from './stage.js';

function addLog(type, msg, topic) { emit('log', { type, msg, topic }); }
function updateStatus(text, className) { emit('status', { text, className }); }

function brokerURL() {
    if (CONFIG.broker_ws_url) return CONFIG.broker_ws_url;
    const host = window.location.hostname || 'localhost';
    return `ws://${host}:7857`;
}

let client = null;

let docWildcard = null;

let pathTopic = null;

let receive = null;

let reporter = null;
let wire = null;

const now = () => performance.timeOrigin + performance.now();
const observe = (entry) => window.__nclPlayerObserver?.record(entry);

export function initMQTT(sceneReceive) {
    receive = sceneReceive;
    const url = brokerURL();
    addLog('system', `Broker: ${url}`);
    wire = createWire({ doc: docPrefix(), receive });
    reporter = createReporter({ publish, pathFor: (path) => wire.pathFor(path) });
    const will = { topic: displayTopic(playerID), payload: '', qos: 1, retain: true };
    client = mqtt.connect(url, { will, resubscribe: false });
    new ResizeObserver(() => publishDisplay(playerID)).observe(stage);
    const scenarioApp = window.__nclPlayerObserver?.app;
    let active = !scenarioApp;

    client.on('connect', () => {
        const app = CONFIG.app_id;
        if (app) setAppTopics(app);
        const topics = [currentAppTopic(), displayTopic(playerID), pathTopic, docWildcard].filter(Boolean);
        client.subscribe(topics, (err, granted) => {
            if (err || granted.some(({ qos }) => qos === 128)) {
                addLog('error', `Erro MQTT: ${err?.message ?? 'inscrição recusada'}`);
                return;
            }
            publishDisplay(playerID, true);
            stage.dataset.mqttReady = playerID;
            observe({ kind: 'player-ready', at: now(), player: playerID });
            updateStatus('Conectado', 'connected');
        });
    });

    client.on('reconnect', () => updateStatus('Reconectando...', 'reconnecting'));
    client.on('close', () => {
        delete stage.dataset.mqttReady;
        updateStatus('Desconectado', 'disconnected');
    });
    client.on('error', (err) => addLog('error', `Erro MQTT: ${err.message}`));

    client.on('message', (topic, message, packet) => {
        const at = now();
        const text = message.toString();
        observe({ kind: 'player-receive', at, topic, payload: text, retained: packet.retain });

        if (topic === currentAppTopic()) {
            emit('wire-in', { topic, payload: text });
            if (scenarioApp) {
                if (packet.retain) return;
                if (active && text.trim() !== scenarioApp) receive({ kind: 'appSwap' });
                active = text.trim() === scenarioApp;
            } else {
                retarget(text.trim());
            }
            return;
        }

        if (topic === pathTopic) {
            emit('wire-in', { topic, payload: text });
            useBundleLocation(text.trim());
            addLog('system', `Bundle location: ${text.trim() || '(vazia)'}`);
            return;
        }

        if (topic === displayTopic(playerID)) {
            emit('wire-in', { topic, payload: text });
            if (text.length === 0) publishDisplay(playerID, true);
            return;
        }

        if (!active) return;
        emit('wire-in', { topic, payload: text });
        wire.receive(topic, text, { retained: packet.retain });
    });
}

function subscribeApp(appId) {
    if (!client || !appId) return;
    setAppTopics(appId);
    for (const topic of [pathTopic, docWildcard]) {
        client.subscribe(topic, (err) => {
            if (!err) addLog('system', `Inscrito em: ${topic}`);
        });
    }
}

function setAppTopics(appId) {
    wire = createWire({ doc: docPrefix(), receive });
    pathTopic = appPathTopic(appId);
    docWildcard = appTopicWildcard();
}

function unsubscribeApp() {
    if (!client) return;
    for (const topic of [pathTopic, docWildcard]) if (topic) client.unsubscribe(topic);
    pathTopic = null;
    docWildcard = null;
    useBundleLocation('');
}

function retarget(appId) {
    if (appId === CONFIG.app_id && docWildcard === appTopicWildcard()) return;

    receive({ kind: 'appSwap' });
    wire.reset();
    receive({ kind: 'fonts', fonts: [] });

    unsubscribeApp();

    if (!appId) {
        addLog('system', 'currentApp vazio: cena encerrada');
        CONFIG.app_id = '';
        return;
    }

    CONFIG.app_id = appId;
    addLog('system', `App atual: ${appId}`);
    subscribeApp(appId);
}

let displayPublished = '';
function publishDisplay(id, connected = false) {
    if (!client?.connected) return;
    const record = displayRecord(id, stage);
    const text = JSON.stringify(record);
    if (text === displayPublished && !connected) return;
    displayPublished = text;
    client.publish(displayTopic(id), text, { qos: 1, retain: true });
    emit('wire-out', { topic: displayTopic(id), payload: record });
}

function publish(topic, payload, keydownAt) {
    if (!client) return;
    const text = JSON.stringify(payload);
    const publishedAt = now();
    client.publish(topic, text);
    if (keydownAt !== undefined) {
        observe({ kind: 'player-key', at: keydownAt, key: payload.key });
        observe({ kind: 'player-publish', at: publishedAt, topic, key: payload.key });
    }
    emit('wire-out', { topic, payload });
}

export function publishEnd(path) {
    reporter?.end(path);
}

export function publishDisplayBegan(path, shown) {
    reporter?.displayBegan(path, shown);
    addLog('event-out', `Exibição iniciada (START ${shown.occurrence}): ${path}`);
}

export function publishShown(report, path, shown) {
    reporter?.shown(report, path, shown);
    addLog('event-out', `Exibição ${report} em ${shown.currentTime}s: ${path}`);
}

export function publishPreparation(path, transition) {
    reporter?.preparation(path, transition);
    addLog('event-out', `Preparação ${transition}: ${path}`);
}

export function publishCanvasAnswer(path, id, answer) {
    reporter?.canvasAnswer(path, id, answer);
    addLog('event-out', `Canvas: resposta ${id} a ${path}`);
}

export function publishKey(key, type, keydownAt) {
    reporter?.key(key, type, keydownAt);
    addLog('event-out', `Tecla: ${key} (${type})`);
}
