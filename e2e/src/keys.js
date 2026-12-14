const BROWSER_KEYS = {
    CURSOR_UP: 'ArrowUp',
    CURSOR_DOWN: 'ArrowDown',
    CURSOR_LEFT: 'ArrowLeft',
    CURSOR_RIGHT: 'ArrowRight',
    ENTER: 'Enter',
    BACK: 'Backspace',
    RED: 'F1',
    GREEN: 'F2',
    YELLOW: 'F3',
    BLUE: 'F4',
    ...Object.fromEntries([...'0123456789'].map((d) => [d, d])),
};

export const NCL_KEYS = Object.keys(BROWSER_KEYS);

export function browserKey(key) {
    const name = BROWSER_KEYS[key];
    if (!name) throw new Error(`no browser key for the NCL key '${key}'`);
    return name;
}
