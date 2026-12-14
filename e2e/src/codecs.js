export async function checkCodecs(mediaTypesByBundle, canPlay) {
    for (const [bundle, mediaTypes] of Object.entries(mediaTypesByBundle)) {
        for (const type of new Set(Object.values(mediaTypes))) {
            if (!type.startsWith('audio/') && !type.startsWith('video/')) continue;
            if (!(await canPlay(type))) throw new Error(`Chrome cannot play ${type}, used by the bundle '${bundle}'`);
        }
    }
}
