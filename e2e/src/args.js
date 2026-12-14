import { PACES } from './pace.js';

export function parseArgs(argv) {
    let select;
    let watch = false;
    let pace;
    let check = false;
    let saveBaseline = false;
    let traceSelector;
    for (let i = 0; i < argv.length; i++) {
        const arg = argv[i];
        if (arg === '-s') {
            const values = [];
            while (i + 1 < argv.length && !argv[i + 1].startsWith('-')) values.push(argv[++i]);
            if (!values.length) throw new Error('-s needs at least one Scenario id, <bundle>/<name> or bundle');
            select = [...(select ?? []), ...values];
        } else if (arg === '-w') {
            watch = true;
        } else if (arg === '--pace') {
            const value = argv[i + 1];
            const paces = Object.keys(PACES).join(' and ');
            if (value === undefined || value.startsWith('-')) throw new Error(`--pace needs a pace: ${paces}`);
            if (!Object.hasOwn(PACES, value)) throw new Error(`unknown pace '${value}' (the paces are ${paces})`);
            pace = value;
            i++;
        } else if (arg === '--check') {
            check = true;
        } else if (arg === '--save-baseline') {
            saveBaseline = true;
        } else if (arg === '--trace') {
            if (i + 1 >= argv.length || argv[i + 1].startsWith('-')) throw new Error('--trace needs one Scenario id or <bundle>/<name>');
            traceSelector = argv[++i];
        } else if (arg.startsWith('-')) {
            throw new Error(`unknown flag '${arg}' (the flags are -s <values...>, -w, --pace <pace>, --check, --save-baseline and --trace <scenario>)`);
        } else {
            throw new Error(`unexpected '${arg}' (select Scenarios with -s <values...>)`);
        }
    }
    if (check && watch) throw new Error('--check runs no Scenario, so -w has nothing to watch');
    if (check && pace) throw new Error('--check runs no Scenario, so it has nothing to pace');
    if (watch && pace) throw new Error('--pace paces an unwatched run; -w sets its own speed');
    if (saveBaseline && (check || watch || pace)) throw new Error('--save-baseline requires an unwatched Fast run');
    if (traceSelector !== undefined) {
        if (select) throw new Error('--trace selects its own Scenario, so leave out -s');
        const flag = [watch && '-w', pace && '--pace', check && '--check', saveBaseline && '--save-baseline'].find(Boolean);
        if (flag) throw new Error(`--trace records an unwatched Fast run, so leave out ${flag}`);
        return { select: [traceSelector], watch, pace, check, saveBaseline, trace: true };
    }
    return { select, watch, pace, check, saveBaseline, trace: false };
}
