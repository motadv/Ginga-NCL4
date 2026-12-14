export const isPlainObject = (v) => v !== null && typeof v === 'object' && !Array.isArray(v);

const COMPARATORS = {
    '>=': { form: '{">=": n}', operand: Number.isFinite, test: (v, n) => v >= n },
    '<=': { form: '{"<=": n}', operand: Number.isFinite, test: (v, n) => v <= n },
    between: {
        form: '{"between": [lo, hi]} with lo <= hi',
        operand: (r) => Array.isArray(r) && r.length === 2 && r.every(Number.isFinite) && r[0] <= r[1],
        test: (v, [lo, hi]) => v >= lo && v <= hi,
    },
};

export const COMPARATOR_FORMS = Object.values(COMPARATORS).map((c) => c.form);

export function isComparator(pattern) {
    if (!isPlainObject(pattern)) return false;
    const keys = Object.keys(pattern);
    return keys.length === 1 && Object.hasOwn(COMPARATORS, keys[0]);
}

export const comparatorKey = (key) => Object.hasOwn(COMPARATORS, key) || /^[<>=!]+$/.test(key);

export function validComparator(v) {
    if (!isComparator(v)) return false;
    const [[op, operand]] = Object.entries(v);
    return COMPARATORS[op].operand(operand);
}

export function matches(pattern, value) {
    return mismatch(pattern, value) === null;
}

export function mismatch(pattern, value, field = '') {
    if (isComparator(pattern)) return compare(pattern, value) ? null : { field, value };
    if (pattern === null || typeof pattern !== 'object') return Object.is(pattern, value) ? null : { field, value };
    if (value === null || typeof value !== 'object' || Array.isArray(pattern) !== Array.isArray(value)) return { field, value };
    for (const key of Object.keys(pattern)) {
        const inner = field ? `${field}.${key}` : key;
        if (!(key in value)) return { field: inner, value: undefined };
        const miss = mismatch(pattern[key], value[key], inner);
        if (miss) return miss;
    }
    return null;
}

function compare(comparator, value) {
    const [[op, operand]] = Object.entries(comparator);
    return typeof value === 'number' && COMPARATORS[op].test(value, operand);
}

export function observed(pattern, value) {
    if (pattern === null || typeof pattern !== 'object' || isComparator(pattern)) return value;
    if (value === null || typeof value !== 'object') return value;
    return Object.fromEntries(Object.keys(pattern).map((key) => [key, observed(pattern[key], value[key])]));
}
