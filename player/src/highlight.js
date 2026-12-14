const BORDER_FIELDS = ['borderColor', 'borderWidth', 'borderTransparency'];

export function missingBorder(focus) {
    return BORDER_FIELDS.filter((name) => !Object.hasOwn(focus, name));
}

export function drawHighlight(content, focus) {
    if (!content) return;
    const drawn = focus && missingBorder(focus).length === 0 && focus.borderWidth !== 0;
    content.style.outlineStyle = drawn ? 'solid' : '';
    content.style.outlineWidth = drawn ? `${Math.abs(focus.borderWidth)}px` : '';
    content.style.outlineOffset = drawn ? `${Math.min(focus.borderWidth, 0)}px` : '';
    content.style.outlineColor = drawn ? borderColour(focus.borderColor, focus.borderTransparency) : '';
}

function borderColour(colour, transparency) {
    if (transparency === 0) return colour;
    const kept = +((1 - transparency) * 100).toFixed(6);
    return `color-mix(in srgb, ${colour} ${kept}%, transparent)`;
}
