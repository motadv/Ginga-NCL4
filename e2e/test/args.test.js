import test from 'node:test';
import assert from 'node:assert/strict';
import { parseArgs } from '../src/args.js';

const defaults = { select: undefined, watch: false, pace: undefined, check: false, saveBaseline: false, trace: false, all: false, shard: undefined, jobs: undefined };

test('no arguments is default mode', () => {
    assert.deepEqual(parseArgs([]), defaults);
});

test('-s takes every value up to the next flag', () => {
    assert.deepEqual(parseArgs(['-s', 'focus/01', 'switch', 'set']), { ...defaults, select: ['focus/01', 'switch', 'set'] });
});

test('-s given twice adds to the selection', () => {
    assert.deepEqual(parseArgs(['-s', 'focus', '-s', 'set/01']), { ...defaults, select: ['focus', 'set/01'] });
});

test('--all includes tv-* Scenarios in an unwatched run', () => {
    assert.deepEqual(parseArgs(['--all']), { ...defaults, all: true });
});

test('-w watches, and ends the values of a -s before it', () => {
    assert.deepEqual(parseArgs(['-w']), { ...defaults, watch: true });
    assert.deepEqual(parseArgs(['-s', 'focus/01', 'switch', '-w']), { ...defaults, select: ['focus/01', 'switch'], watch: true });
});

test('-s with no value, an unknown flag or a stray value is refused', () => {
    assert.throws(() => parseArgs(['-s']), { message: '-s needs at least one Scenario id, <bundle>/<name> or bundle' });
    assert.throws(() => parseArgs(['-s', 'focus', '-x']), { message: "unknown flag '-x' (the flags are -s <values...>, --all, -w, --pace <pace>, --shard <k/N>, -j <n>, --check, --save-baseline and --trace <scenario>)" });
    assert.throws(() => parseArgs(['focus']), { message: "unexpected 'focus' (select Scenarios with -s <values...>)" });
});

test('--check checks the selected Scenarios, and has nothing to watch', () => {
    assert.deepEqual(parseArgs(['--check']), { ...defaults, check: true });
    assert.deepEqual(parseArgs(['-s', 'focus', '--check']), { ...defaults, select: ['focus'], check: true });
    assert.throws(() => parseArgs(['--check', '-w']), { message: '--check runs no Scenario, so -w has nothing to watch' });
});

test('--pace runs the selected Scenarios headless at Normal or Fast pace', () => {
    assert.deepEqual(parseArgs(['--pace', 'normal']), { ...defaults, pace: 'normal' });
    assert.deepEqual(parseArgs(['-s', 'tv-shopping', '--pace', 'fast']), { ...defaults, select: ['tv-shopping'], pace: 'fast' });
    assert.throws(() => parseArgs(['--pace']), { message: '--pace needs a pace: normal and fast' });
    assert.throws(() => parseArgs(['--pace', 'slow']), { message: "unknown pace 'slow' (the paces are normal and fast)" });
    assert.throws(() => parseArgs(['--pace', 'normal', '-w']), { message: '--pace paces an unwatched run; -w sets its own speed' });
    assert.throws(() => parseArgs(['--pace', 'normal', '--check']), { message: '--check runs no Scenario, so it has nothing to pace' });
});

test('--shard splits an unwatched run into deterministic slices', () => {
    assert.deepEqual(parseArgs(['--all', '--shard', '2/3']), { ...defaults, all: true, shard: { index: 2, total: 3 } });
    assert.throws(() => parseArgs(['--shard']), /--shard needs <index>\/<total>/);
    assert.throws(() => parseArgs(['--shard', '0/3']), /invalid shard/);
    assert.throws(() => parseArgs(['--shard', '4/3']), /invalid shard/);
    assert.throws(() => parseArgs(['--shard', '1/2', '-w']), /leave out --shard/);
    assert.throws(() => parseArgs(['--shard', '1/2', '--check']), /leave out --shard/);
    assert.throws(() => parseArgs(['--shard', '1/2', '--save-baseline']), /requires an unwatched Fast run/);
});

test('-j sets parallel worker count for an unwatched Fast run', () => {
    assert.deepEqual(parseArgs(['-j', '4']), { ...defaults, jobs: 4 });
    assert.deepEqual(parseArgs(['--jobs', '1']), { ...defaults, jobs: 1 });
    assert.throws(() => parseArgs(['-j']), /needs a positive integer/);
    assert.throws(() => parseArgs(['-j', '0']), /needs a positive integer/);
    assert.throws(() => parseArgs(['-j', '2', '-w']), /leave out -j/);
    assert.throws(() => parseArgs(['-j', '2', '--check']), /leave out -j/);
    assert.throws(() => parseArgs(['-j', '2', '--pace', 'normal']), /leave out -j/);
    assert.throws(() => parseArgs(['-j', '2', '--save-baseline']), /requires an unwatched Fast run/);
});

test('--save-baseline can select Scenarios and requires an unwatched Fast run', () => {
    assert.equal(parseArgs(['-s', 'focus/03', '--save-baseline']).saveBaseline, true);
    for (const flag of ['-w', '--check']) {
        assert.throws(() => parseArgs([flag, '--save-baseline']), /requires an unwatched Fast run/);
    }
    assert.throws(() => parseArgs(['--pace', 'normal', '--save-baseline']), /requires an unwatched Fast run/);
});

test('--trace selects the one Scenario it records', () => {
    assert.deepEqual(parseArgs(['--trace', 'focus/03']), { ...defaults, select: ['focus/03'], trace: true });
    assert.throws(() => parseArgs(['--trace']), { message: '--trace needs one Scenario id or <bundle>/<name>' });
    assert.throws(() => parseArgs(['--trace', 'focus/03', 'focus/04']), { message: "unexpected 'focus/04' (select Scenarios with -s <values...>)" });
});

test('--trace records an unwatched Fast run of its own Scenario, never a Baseline', () => {
    assert.throws(() => parseArgs(['-s', 'focus', '--trace', 'focus/03']), { message: '--trace selects its own Scenario, so leave out -s' });
    for (const flag of ['-w', '--check', '--save-baseline', '--all']) {
        assert.throws(() => parseArgs(['--trace', 'focus/03', flag]), { message: `--trace records an unwatched Fast run, so leave out ${flag}` });
    }
    assert.throws(() => parseArgs(['--trace', 'focus/03', '--pace', 'normal']), { message: '--trace records an unwatched Fast run, so leave out --pace' });
    assert.throws(() => parseArgs(['--trace', 'focus/03', '--shard', '1/2']), { message: '--trace records an unwatched Fast run, so leave out --shard' });
    assert.throws(() => parseArgs(['--trace', 'focus/03', '-j', '2']), { message: '--trace records an unwatched Fast run, so leave out -j' });
});
