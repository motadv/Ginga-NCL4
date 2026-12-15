import { PACES } from './pace.js';

export function parseArgs(argv) {
    let select;
    let watch = false;
    let pace;
    let check = false;
    let saveBaseline = false;
    let traceSelector;
    let all = false;
    let shard;
    let jobs;
    for (let i = 0; i < argv.length; i++) {
        const arg = argv[i];
        if (arg === '-s') {
            const values = [];
            while (i + 1 < argv.length && !argv[i + 1].startsWith('-')) values.push(argv[++i]);
            if (!values.length) throw new Error('-s needs at least one Scenario id, <bundle>/<name> or bundle');
            select = [...(select ?? []), ...values];
        } else if (arg === '-w') {
            watch = true;
        } else if (arg === '--all') {
            all = true;
        } else if (arg === '--pace') {
            const value = argv[i + 1];
            const paces = Object.keys(PACES).join(' and ');
            if (value === undefined || value.startsWith('-')) throw new Error(`--pace needs a pace: ${paces}`);
            if (!Object.hasOwn(PACES, value)) throw new Error(`unknown pace '${value}' (the paces are ${paces})`);
            pace = value;
            i++;
        } else if (arg === '--shard') {
            const value = argv[i + 1];
            const match = value && /^(\d+)\/(\d+)$/.exec(value);
            if (!match) throw new Error('--shard needs <index>/<total> with positive integers, such as 1/3');
            const index = Number(match[1]);
            const total = Number(match[2]);
            if (index < 1 || total < 1 || index > total) throw new Error(`invalid shard '${value}' (index must be between 1 and total)`);
            shard = { index, total };
            i++;
        } else if (arg === '-j' || arg === '--jobs') {
            const value = argv[i + 1];
            if (!value || !/^[1-9]\d*$/.test(value)) throw new Error(`${arg} needs a positive integer`);
            jobs = Number(value);
            i++;
        } else if (arg === '--check') {
            check = true;
        } else if (arg === '--save-baseline') {
            saveBaseline = true;
        } else if (arg === '--trace') {
            if (i + 1 >= argv.length || argv[i + 1].startsWith('-')) throw new Error('--trace needs one Scenario id or <bundle>/<name>');
            traceSelector = argv[++i];
        } else if (arg.startsWith('-')) {
            throw new Error(`unknown flag '${arg}' (the flags are -s <values...>, --all, -w, --pace <pace>, --shard <k/N>, -j <n>, --check, --save-baseline and --trace <scenario>)`);
        } else {
            throw new Error(`unexpected '${arg}' (select Scenarios with -s <values...>)`);
        }
    }
    if (check && watch) throw new Error('--check runs no Scenario, so -w has nothing to watch');
    if (check && pace) throw new Error('--check runs no Scenario, so it has nothing to pace');
    if (check && shard) throw new Error('--check validates the whole suite, so leave out --shard');
    if (check && jobs !== undefined) throw new Error('--check runs no Scenario, so leave out -j');
    if (watch && pace) throw new Error('--pace paces an unwatched run; -w sets its own speed');
    if (watch && shard) throw new Error('-w watches Scenarios sequentially, so leave out --shard');
    if (watch && jobs !== undefined) throw new Error('-w watches Scenarios sequentially, so leave out -j');
    if (saveBaseline && (check || watch || pace || shard || (jobs !== undefined && jobs > 1))) {
        throw new Error('--save-baseline requires an unwatched Fast run');
    }
    if (pace && jobs !== undefined && jobs > 1) throw new Error('--pace runs sequentially, so leave out -j');
    if (traceSelector !== undefined) {
        if (select) throw new Error('--trace selects its own Scenario, so leave out -s');
        const flag = [
            watch && '-w', pace && '--pace', check && '--check', saveBaseline && '--save-baseline',
            all && '--all', shard && '--shard', jobs !== undefined && '-j',
        ].find(Boolean);
        if (flag) throw new Error(`--trace records an unwatched Fast run, so leave out ${flag}`);
        return { select: [traceSelector], watch, pace, check, saveBaseline, trace: true, all, shard, jobs };
    }
    return { select, watch, pace, check, saveBaseline, trace: false, all, shard, jobs };
}
