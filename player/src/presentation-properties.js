export function applyProperties(content, properties, text) {
    if (!content) return;
    for (const [name, value] of Object.entries(properties)) applyProperty(content, name, value, text);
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
    zIndex: { style: 'zIndex', value: String },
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
