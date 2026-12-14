import { CONFIG } from '../config.js';

export function docPrefix() {
    return `aop/${CONFIG.service_id}/${CONFIG.app_id}/doc`;
}

export const displayTopic = (id) => `aop/${CONFIG.service_id}/display/${id}`;

export function appTopicWildcard() {
    return `${docPrefix()}/#`;
}

export function currentAppTopic() {
    return `aop/${CONFIG.service_id}/currentApp`;
}

export function appPathTopic(appId) {
    return `aop/${CONFIG.service_id}/${appId}/path`;
}
