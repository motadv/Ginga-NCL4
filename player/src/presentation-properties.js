export function applyProperties(content, properties, text) {
    if (!content) return;
    for (const [name, value] of Object.entries(properties)) {
        stopChange(content, name);
        if (isChange(value)) drawChange(content, name, value, text);
        else applyProperty(content, name, value, text);
    }
}

// A Gradual attribution arrives as one change, drawn here frame by frame from its start instant, so a late joiner shows the right position.
export function isChange(value) {
    return value !== null && typeof value === 'object' && Object.hasOwn(value, 'to') && Object.hasOwn(value, 'startedAt');
}

export function changeAt({ from, to, startedAt, duration, steps }, now) {
    const progress = duration > 0 ? Math.min(Math.max((now - startedAt) / (duration * 1000), 0), 1) : 1;
    const step = (i) => stepped(progress, steps?.[Math.min(i, steps.length - 1)]);
    if (typeof to === 'number') return between(from, to, step(0));
    if (typeof to === 'string' && HEX.test(to) && HEX.test(from)) return hexColor(channels(from).map((c, i) => between(c, channels(to)[i], step(i))));
    if (to !== null && typeof to === 'object' && 'fraction' in to) {
        return { fraction: between(from.fraction, to.fraction, step(0)), px: between(from.px, to.px, step(0)) };
    }
    return progress >= 1 ? to : from;
}

// stepped moves in whole steps, each covering step of the change, and reaches the end only when the change does (A.3.14 p.142).
function stepped(progress, step) {
    if (progress >= 1 || !step) return progress;
    return Math.min(Math.floor(progress / step + 1e-9) * step, 1);
}

const between = (from, to, share) => from + (to - from) * share;

const HEX = /^#[0-9a-f]{6}$/i;
const channels = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
const hexColor = (rgb) => `#${rgb.map((c) => Math.round(c).toString(16).padStart(2, '0')).join('')}`;

const frames = {
    now: () => Date.now(),
    request: (draw) => (globalThis.requestAnimationFrame ?? ((f) => setTimeout(f, 16)))(draw),
    cancel: (id) => (globalThis.cancelAnimationFrame ?? clearTimeout)(id),
};

const drawing = new WeakMap();

function drawChange(content, name, change, text) {
    const handles = drawing.get(content) ?? new Map();
    drawing.set(content, handles);
    const draw = () => {
        const now = frames.now();
        applyProperty(content, name, changeAt(change, now), text);
        if (now >= change.startedAt + change.duration * 1000) handles.delete(name);
        else handles.set(name, frames.request(draw));
    };
    draw();
}

function stopChange(content, name) {
    const handles = drawing.get(content);
    if (!handles?.has(name)) return;
    frames.cancel(handles.get(name));
    handles.delete(name);
}

export const GEOMETRY = ['left', 'top', 'width', 'height'];

export function cssLength({ fraction, px }) {
    const pct = +(fraction * 100).toFixed(6);
    if (pct === 0) return `${px}px`;
    if (px === 0) return `${pct}%`;
    return `calc(${pct}% ${px < 0 ? '-' : '+'} ${Math.abs(px)}px)`;
}

const PROPERTIES = {
    ...Object.fromEntries(GEOMETRY.map((name) => [name, { style: name, value: cssLength }])),
    zIndex: { style: 'zIndex', value: (v) => String(Math.round(v)) },
    visible: { style: 'visibility', value: (v) => (v ? 'visible' : 'hidden') },
    transparency: { style: 'opacity', value: (v) => String(1 - v) },
    soundLevel: { volume: true, value: (v) => v },
    background: { style: 'backgroundColor', value: String },
    fontFamily: { family: true },
    fontSize: { text: 'fontSize', value: (px) => `${px}px` },
    fontStyle: { text: 'fontStyle', value: String },
    fontVariant: { text: 'fontVariant', value: String },
    fontWeight: { text: 'fontWeight', value: String },
    fontColor: { text: 'color', value: String },
    style: { sheet: true },
};

export const PRESENTATION_PROPERTIES = Object.keys(PROPERTIES);

export function missingProperties(properties = {}) {
    return PRESENTATION_PROPERTIES.filter((name) => !Object.hasOwn(properties, name));
}

function applyProperty(content, name, value, text) {
    if (!Object.hasOwn(PROPERTIES, name)) return;
    const property = PROPERTIES[name];
    if (property.style) content.style[property.style] = property.value(value);
    else if (property.text) text?.set(property.text, property.value(value));
    else if (property.family) text?.family(value);
    else if (property.sheet) text?.sheet(value);
    else if ('volume' in content) content.volume = property.value(value);
}
