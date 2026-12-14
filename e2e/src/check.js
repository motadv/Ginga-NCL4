import { stateKey } from './state.js';
import { OTHERS } from './assertion.js';
import { NCL_KEYS } from './keys.js';
import { COMPARATOR_FORMS, comparatorKey, isPlainObject as isObject, validComparator } from './match.js';
import { STEP_TYPES, isCheck } from './runner.js';

const text = (value) => typeof value === 'string' && value.trim() !== '';
const range = (value) => Array.isArray(value) && value.length === 2 && value.every(Number.isFinite) && value[0] >= 0 && value[0] <= value[1];
const points = (value) => isObject(value) && Object.keys(value).length > 0 &&
    Object.entries(value).every(([point, color]) => /^(0|[1-9]\d*),(0|[1-9]\d*)$/.test(point) &&
        point.split(',').every((n) => Number.isSafeInteger(Number(n))) && typeof color === 'string' && /^#[0-9a-f]{6}$/i.test(color));

export function checkScenarios(scenarios, paths, wirePaths = {}, wireInterfaces = {}) {
    const problems = [];
    for (const scenario of scenarios) {
        const report = (where, problem) => problems.push(`${scenario.id}${where}: ${problem}`);
        if (!text(scenario.title) || /[\r\n]/.test(scenario.title)) report('', 'title is required, one line shown on the Player page');
        if (!text(scenario.tests) || /[\r\n]/.test(scenario.tests)) report('', 'tests is required, one behaviour with its norm citation');
        for (const field of ['watch', 'norm']) {
            if (Object.hasOwn(scenario, field)) report('', `unknown field '${field}'`);
        }
        const { expectedErrors, disabled, steps } = scenario;
        if (expectedErrors !== undefined && !(Array.isArray(expectedErrors) && expectedErrors.length && expectedErrors.every(text))) {
            report('', 'expectedErrors must be a list of sources the Scenario expects console errors from');
        }
        if (disabled !== undefined && !text(disabled)) report('', 'disabled must say why the Scenario is off, naming its issue');
        if (!Array.isArray(steps) || !steps.length) {
            report('', 'steps must be a list of at least one step');
            continue;
        }
        const nodes = wirePaths[scenario.bundle] && new Set(wirePaths[scenario.bundle]);
        const interfaces = new Set(wireInterfaces[scenario.bundle] ?? []);
        const body = wirePaths[scenario.bundle]?.find((path) => !path.includes('/'));
        const known = paths[scenario.bundle] && new Set(paths[scenario.bundle]);
        for (const [index, step] of steps.entries()) {
            const place = ` step ${index + 1}`;
            if (!isObject(step)) {
                report(place, 'a step must be an object');
                continue;
            }
            const types = STEP_TYPES.filter((type) => Object.hasOwn(step, type));
            if (types.length !== 1) {
                const field = Object.keys(step).find((key) => key !== 'see');
                report(place, types.length ? `a step has one type, found ${types.join(', ')}` : `unknown step type ${quote(field)} (use ${STEP_TYPES.join(', ')})`);
                continue;
            }
            const [type] = types;
            const where = `${place} (${type})`;
            const errors = stepProblems(type, step);
            errors.forEach((problem) => report(where, problem));
            const pattern = step.expect ?? step.never;
            if (!errors.length && pattern && !pattern.stage && nodes) {
                for (const key of Object.keys(pattern).filter((key) => key !== 'editResults')) {
                    const parsed = stateKey(key);
                    const implicitProperty = parsed?.event === 'attributionEvent' && nodes.has(parsed.path.slice(0, parsed.path.lastIndexOf('/')));
                    if (parsed?.path && !nodes.has(parsed.path) && !interfaces.has(parsed.path) && !implicitProperty) {
                        report(where, `the state key ${quote(key)} is not in the bundle ${scenario.bundle}`);
                    }
                }
            }
            if (errors.length || !known) continue;
            const named = pattern?.stage ? probedPaths(pattern.stage) : [];
            for (const path of named.filter((name) => !known.has(name))) {
                report(where, `the object path ${quote(path)} is not in the bundle ${scenario.bundle}`);
            }
            const checkedNodes = Array.isArray(step.expect?.nodes) ? step.expect.nodes.filter((node) => text(node?.id) && node.id !== body).map((node) => node.id) : [];
            const added = [...addedPath(step.edit), ...checkedNodes];
            for (const path of added) {
                known.add(path);
                if (body) nodes.add(path.startsWith(body + '/') ? path : `${body}/${path}`);
            }
        }
    }
    return problems;
}

function stepProblems(type, step) {
    const allowed = [type, 'see', ...(isCheck(type) ? ['within'] : [])];
    const problems = Object.keys(step).filter((field) => !allowed.includes(field)).map((field) => `unknown field ${quote(field)}`);
    if (!text(step.see) || /[\r\n]/.test(step.see)) problems.push('see is required, one line describing what the viewer sees');
    if ('within' in step && isCheck(type) && !range(step.within)) problems.push('within must be [lo, hi] in ms with 0 <= lo <= hi');
    const value = step[type];
    switch (type) {
        case 'key':
            if (!NCL_KEYS.includes(value)) problems.push(`key must be a Player key such as CURSOR_UP or ENTER, got ${quote(value)}`);
            break;
        case 'recognize':
            if (!isObject(value) || Object.keys(value).length !== 2 || typeof value.modality !== 'string' ||
                !/^[a-z][a-zA-Z0-9]*$/.test(value.modality) || !text(value.key)) problems.push('recognize must have a modality such as handPose and a non-empty key');
            break;
        case 'edit':
            if (!isObject(value) || !text(value.id) || !text(value.command)) problems.push('edit must be an editing command object with a non-empty id and command');
            break;
        case 'expect':
        case 'never':
            problems.push(...patternProblems(value));
            break;
        case 'pixels':
            if (!points(value)) problems.push('pixels must map x,y coordinates to #rrggbb colours');
            break;
        case 'capture':
            if (value !== true) problems.push('capture must be true');
            break;
    }
    return problems;
}

function patternProblems(pattern) {
    if (isObject(pattern) && Object.hasOwn(pattern, 'stage') && Object.keys(pattern).length === 1) return stageProblems(pattern.stage) ?? [];
    return statePatternProblems(pattern);
}

function addedPath(payload) {
    if (!isObject(payload) || payload.command !== 'addNode' || typeof payload.xmlNode !== 'string') return [];
    const id = payload.xmlNode.match(/^\s*<\w+\b[^>]*\sid="([^"]+)"/)?.[1];
    if (!id) return [];
    return [(payload.parentId || payload.compositeId) ? `${payload.parentId || payload.compositeId}/${id}` : id];
}

function stageProblems(probe) {
    if (!isObject(probe)) return [`stage must be an assertion keyed by object path, got ${JSON.stringify(probe)}`];
    const problems = [];
    for (const [key, pattern] of Object.entries(probe)) {
        if (pattern !== null && !isObject(pattern)) problems.push(`the pattern for ${quote(key)} must be an object, or null for off the stage, not ${JSON.stringify(pattern)}`);
        else problems.push(...comparatorProblems('stage', pattern, key));
    }
    return problems;
}

const probedPaths = (probe) => Object.keys(probe).filter((key) => key !== OTHERS);

const looksLikeComparator = (v) => isObject(v) && Object.keys(v).some(comparatorKey);
const comparatorList = `${COMPARATOR_FORMS.slice(0, -1).join(', ')} and ${COMPARATOR_FORMS.at(-1)}`;

function comparatorProblems(where, pattern, field = '') {
    if (looksLikeComparator(pattern)) {
        return validComparator(pattern) ? [] : [`${where} has a bad comparator at ${field}: ${JSON.stringify(pattern)} (the comparators are ${comparatorList})`];
    }
    if (pattern === null || typeof pattern !== 'object') return [];
    return Object.entries(pattern).flatMap(([key, v]) => comparatorProblems(where, v, field ? `${field}.${key}` : key));
}

const quote = (v) => (typeof v === 'string' ? `'${v}'` : JSON.stringify(v));

function statePatternProblems(pattern) {
    if (!isObject(pattern) || !Object.keys(pattern).length) return ['the pattern must have a stage or state keys'];
    const problems = comparatorProblems('state', pattern);
    for (const [key, value] of Object.entries(pattern)) {
        if (key === 'editResults') {
            if (!isObject(value)) problems.push('editResults must be keyed by edit id');
            continue;
        }
        const parsed = stateKey(key);
        if (!parsed || parsed.leaf === 'actionNotification') problems.push(`invalid state key ${quote(key)}`);
    }
    return problems;
}
