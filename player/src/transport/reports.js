import { docPrefix } from './topics.js';

const keyTransitions = { press: 'starts', release: 'stops' };

export function endReport() {
    return { transition: 'stops' };
}

export function displayBeganReport({ occurrence, currentTime, shownAt }, sentAt) {
    return { report: 'displayBegan', occurrence, ...(typeof currentTime === 'number' && { currentTime }), shownAt, sentAt };
}

export function shownReport(report, { occurrence, currentTime, shownAt }, sentAt) {
    return { report, occurrence, currentTime, shownAt, sentAt };
}

export function preparationReport(transition) {
    return { transition };
}

export function keyReport(key, type) {
    return { transition: keyTransitions[type], key };
}

function nodeTopic(path, eventClass, notification) {
    return `${docPrefix()}/${path}/${eventClass}/${notification}`;
}

export function createReporter({ publish, now = Date.now, pathFor = (path) => path }) {
    const send = publish;
    return {
        end: (path) => send(nodeTopic(pathFor(path), 'presentationEvent', 'eventNotification'), endReport()),
        displayBegan: (path, shown) => send(nodeTopic(pathFor(path), 'presentationEvent', 'displayNotification'), displayBeganReport(shown, now())),
        shown: (report, path, shown) => send(nodeTopic(pathFor(path), 'presentationEvent', 'displayNotification'), shownReport(report, shown, now())),
        preparation: (path, transition) => send(nodeTopic(pathFor(path), 'preparationEvent', 'eventNotification'), preparationReport(transition)),
        key: (key, type, keydownAt) => send(`${docPrefix()}/keyEvent/eventNotification`, keyReport(key, type), keydownAt),
        canvasAnswer: (path, id, answer) => send(`${docPrefix()}/${pathFor(path)}/canvas/answer`, { id, ...answer }),
    };
}
