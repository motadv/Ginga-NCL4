import { emit, on } from './bus.js';
import { publishCanvasAnswer, publishDisplayBegan, publishEnd, publishKey, publishPreparation, publishShown } from './transport.js';

export function sceneReport(e) {
    switch (e.kind) {
        case 'onEnd':
            emit('autonomousEvent', { kind: 'onEnd', path: e.path });
            break;
        case 'preparation':
            emit('autonomousEvent', { kind: 'preparation', path: e.path, transition: e.transition });
            break;
        case 'displayBegan':
            emit('autonomousEvent', { kind: 'displayBegan', path: e.path, occurrence: e.occurrence, currentTime: e.currentTime, shownAt: e.shownAt });
            break;
        case 'seeked':
        case 'resumed':
        case 'stalled':
        case 'playing':
            emit('autonomousEvent', { kind: 'shown', report: e.kind, path: e.path, occurrence: e.occurrence, currentTime: e.currentTime, shownAt: e.shownAt });
            break;
        case 'canvas-answer':
            publishCanvasAnswer(e.path, e.id, e.answer);
            break;
        case 'scene-change':
            emit('scene-change');
            break;
        case 'log':
            emit('log', { type: e.type, msg: e.msg, topic: e.topic });
            break;
    }
}

export function reportAutonomousEvents() {
    on('autonomousEvent', (e) => {
        switch (e.kind) {
            case 'onEnd':
                publishEnd(e.path);
                break;
            case 'preparation':
                publishPreparation(e.path, e.transition);
                break;
            case 'displayBegan':
                publishDisplayBegan(e.path, e);
                break;
            case 'shown':
                publishShown(e.report, e.path, e);
                break;
            case 'key':
                publishKey(e.key, e.type, e.keydownAt);
                break;
        }
    });
}
