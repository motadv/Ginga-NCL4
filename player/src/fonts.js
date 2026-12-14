import { mediaURL } from './config.js';

const families = new Map();
let declared = [];
let added = [];
let loading = Promise.resolve();

const keyOf = (family) => String(family).toLowerCase().replace(/\s+/g, '');

export function familyOf(face) {
    return families.get(keyOf(face)) ?? face;
}

let resident;
export const fontsLoaded = () => Promise.all([loading, (resident ??= loadResident())]);

// declaredFaces names the document's fonts for a page that cannot share the Player's FontFaceSet.
export function declaredFaces() {
    return declared.map(({ family, src, style, weight }) => ({ family, src: mediaURL(src), style, weight }));
}

function loadResident() {
    const faces = globalThis.document?.fonts;
    if (!faces) return Promise.resolve();
    return Promise.allSettled(['', 'bold ', 'italic ', 'italic bold '].map((style) => faces.load(`${style}16px "Noto Sans"`)));
}

export function useFonts(fonts, { faces = globalThis.document?.fonts, makeFace = defaultFace } = {}) {
    for (const face of added) faces?.delete(face);
    families.clear();
    declared = fonts;
    added = [];
    for (const { family } of fonts) families.set(keyOf(family), family);
    if (!faces) return (loading = Promise.resolve());
    added = fonts.map(makeFace);
    added.forEach((face) => faces.add(face));
    loading = Promise.allSettled(added.map((face) => face.load())).then(() => undefined);
    return loading;
}

function defaultFace({ family, src, style, weight }) {
    return new FontFace(family, `url("${mediaURL(src)}")`, { style, weight });
}
