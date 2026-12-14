export function observeStage(probeStage) {
    if (!window.__nclPlayerObserver) return;
    const stamp = () => performance.timeOrigin + performance.now();
    const pending = new Set();
    const send = (change, el, extra = {}) => {
        const sent = window.__e2eStage({ at: stamp(), change, path: el.id, media: probeStage(), ...extra });
        pending.add(sent);
        void sent.then(() => pending.delete(sent), () => pending.delete(sent));
    };
    window.__e2eProbeStage = async () => {
        const sample = { at: stamp(), media: probeStage() };
        // Earlier stage observations can still be crossing the browser binding.
        await Promise.all(pending);
        return sample;
    };

    function onDrawn(el) {
        const drawn = () => send('draw', el);
        switch (el.tagName) {
            case 'IMG':
                if (el.complete && el.naturalWidth) drawn();
                else el.addEventListener('load', drawn, { once: true });
                break;
            case 'VIDEO':
                el.requestVideoFrameCallback((at) => send('draw', el, { at: performance.timeOrigin + at }));
                break;
            case 'IFRAME':
                el.addEventListener('load', drawn, { once: true });
                break;
            case 'DIV':
                if (el.shadowRoot) {
                    // A text media draws inside its shadow root, which the stage observer does not reach.
                    const shown = () => el.shadowRoot.textContent && drawn();
                    new MutationObserver(shown).observe(el.shadowRoot, { childList: true, subtree: true, characterData: true });
                    shown();
                } else if (el.textContent) drawn();
                break;
        }
    }

    document.addEventListener('DOMContentLoaded', () => {
        const stage = document.getElementById('stage');
        new MutationObserver((records) => {
            const styled = new Set();
            for (const record of records) {
                if (record.type === 'attributes') {
                    if (record.target !== stage) styled.add(record.target);
                } else if (record.target === stage) {
                    record.addedNodes.forEach((node) => {
                        if (node.nodeType !== Node.ELEMENT_NODE) return;
                        send('attach', node);
                        onDrawn(node);
                    });
                    record.removedNodes.forEach((node) => node.nodeType === Node.ELEMENT_NODE && send('detach', node));
                } else if (record.target.tagName === 'DIV' && record.addedNodes.length) {
                    send('draw', record.target);
                }
            }
            styled.forEach((el) => send('style', el, { style: el.style.cssText }));
        }).observe(stage, { childList: true, subtree: true, attributes: true, attributeFilter: ['style'] });
    });
}

export function probeStage() {
    // A Scenario names a media by its path on the bundle host, whichever origin serves the bundle.
    const hostPath = (src) => {
        const url = src && new URL(src, location.href);
        return url && /^https?:$/.test(url.protocol) ? url.pathname + url.search : src;
    };
    return [...document.querySelectorAll('#stage .ncl-media')].flatMap((el) => {
        const computed = getComputedStyle(el);
        if (computed.display === 'none') return [];
        const box = el.getBoundingClientRect();
        const media = {
            path: el.id,
            tag: el.tagName.toLowerCase(),
            src: hostPath(el.getAttribute('src') ?? el.dataset.src),
            geometry: { left: el.style.left, top: el.style.top, width: el.style.width, height: el.style.height },
            box: { x: Math.round(box.x), y: Math.round(box.y), width: Math.round(box.width), height: Math.round(box.height) },
            zIndex: /^-?\d+$/.test(el.style.zIndex) ? Number(el.style.zIndex) : null,
            visible: computed.visibility !== 'hidden',
            opacity: Number(computed.opacity),
            highlight: el.style.outlineStyle === 'solid' ? { color: el.style.outlineColor, width: el.style.outlineWidth, offset: el.style.outlineOffset } : null,
        };
        if (el.tagName === 'DIV') media.text = (el.shadowRoot ?? el).textContent;
        const written = el.shadowRoot?.lastElementChild;
        if (written) {
            const font = getComputedStyle(written);
            media.font = { family: font.fontFamily, size: font.fontSize, style: font.fontStyle, variant: font.fontVariant,
                weight: font.fontWeight, color: font.color };
        }
        if (el instanceof HTMLMediaElement) media.play = { paused: el.paused, ended: el.ended, currentTime: el.currentTime };
        return media;
    });
}
