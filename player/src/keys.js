const KEYS = {
    ArrowUp: 'CURSOR_UP',
    ArrowDown: 'CURSOR_DOWN',
    ArrowLeft: 'CURSOR_LEFT',
    ArrowRight: 'CURSOR_RIGHT',
    PageUp: 'CURSOR_LEFT',
    PageDown: 'CURSOR_RIGHT',
    Enter: 'ENTER',
    Backspace: 'BACK',
    BrowserBack: 'BACK',
    ColorF0Red: 'RED',
    ColorF1Green: 'GREEN',
    ColorF2Yellow: 'YELLOW',
    ColorF3Blue: 'BLUE',
    F1: 'RED',
    F2: 'GREEN',
    F3: 'YELLOW',
    F4: 'BLUE',
};

export function nclKey(browserKey) {
    if (/^[0-9]$/.test(browserKey)) return browserKey;
    return KEYS[browserKey] ?? null;
}

export function createHeldKeys() {
    const held = new Set();
    return {
        press(key) {
            held.add(key);
        },
        release(key) {
            return held.delete(key);
        },
        releaseAll() {
            const keys = [...held];
            held.clear();
            return keys;
        },
    };
}
