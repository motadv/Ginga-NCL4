import test from 'node:test';
import assert from 'node:assert/strict';
import { parseArgs } from '../src/args.js';

test('no arguments is full mode', () => {
    assert.deepEqual(parseArgs([]), { select: undefined, watch: false, pace: undefined, check: false, saveBaseline: false, trace: false });
});

test('-s takes every value up to the next flag', () => {
    assert.deepEqual(parseArgs(['-s', 'focus/01', 'switch', 'set']), { select: ['focus/01', 'switch', 'set'], watch: false, pace: undefined, check: false, saveBaseline: false, trace: false });
});

test('-s given twice adds to the selection', () => {
    assert.deepEqual(parseArgs(['-s', 'focus', '-s', 'set/01']), { select: ['focus', 'set/01'], watch: false, pace: undefined, check: false, saveBaseline: false, trace: false });
});

test('-w watches, and ends the values of a -s before it', () => {
    assert.deepEqual(parseArgs(['-w']), { select: undefined, watch: true, pace: undefined, check: false, saveBaseline: false, trace: false });
    assert.deepEqual(parseArgs(['-s', 'focus/01', 'switch', '-w']), { select: ['focus/01', 'switch'], watch: true, pace: undefined, check: false, saveBaseline: false, trace: false });
});

test('-s with no value, an unknown flag or a stray value is refused', () => {
    assert.throws(() => parseArgs(['-s']), { message: '-s needs at least one Scenario id, <bundle>/<name> or bundle' });
    assert.throws(() => parseArgs(['-s', 'focus', '-x']), { message: "unknown flag '-x' (the flags are -s <values...>, -w, --pace <pace>, --check, --save-baseline and --trace <scenario>)" });
    assert.throws(() => parseArgs(['focus']), { message: "unexpected 'focus' (select Scenarios with -s <values...>)" });
});

test('--check checks the selected Scenarios, and has nothing to watch', () => {
    assert.deepEqual(parseArgs(['--check']), { select: undefined, watch: false, pace: undefined, check: true, saveBaseline: false, trace: false });
    assert.deepEqual(parseArgs(['-s', 'focus', '--check']), { select: ['focus'], watch: false, pace: undefined, check: true, saveBaseline: false, trace: false });
    assert.throws(() => parseArgs(['--check', '-w']), { message: '--check runs no Scenario, so -w has nothing to watch' });
});

test('--pace runs the selected Scenarios headless at Normal or Fast pace', () => {
    assert.deepEqual(parseArgs(['--pace', 'normal']), { select: undefined, watch: false, pace: 'normal', check: false, saveBaseline: false, trace: false });
    assert.deepEqual(parseArgs(['-s', 'tv-shopping', '--pace', 'fast']), { select: ['tv-shopping'], watch: false, pace: 'fast', check: false, saveBaseline: false, trace: false });
    assert.throws(() => parseArgs(['--pace']), { message: '--pace needs a pace: normal and fast' });
    assert.throws(() => parseArgs(['--pace', 'slow']), { message: "unknown pace 'slow' (the paces are normal and fast)" });
    assert.throws(() => parseArgs(['--pace', 'normal', '-w']), { message: '--pace paces an unwatched run; -w sets its own speed' });
    assert.throws(() => parseArgs(['--pace', 'normal', '--check']), { message: '--check runs no Scenario, so it has nothing to pace' });
});

test('--save-baseline can select Scenarios and requires an unwatched Fast run', () => {
    assert.equal(parseArgs(['-s', 'focus/03', '--save-baseline']).saveBaseline, true);
    for (const flag of ['-w', '--check']) {
        assert.throws(() => parseArgs([flag, '--save-baseline']), /requires an unwatched Fast run/);
    }
    assert.throws(() => parseArgs(['--pace', 'normal', '--save-baseline']), /requires an unwatched Fast run/);
});

test('--trace selects the one Scenario it records', () => {
    assert.deepEqual(parseArgs(['--trace', 'focus/03']), { select: ['focus/03'], watch: false, pace: undefined, check: false, saveBaseline: false, trace: true });
    assert.throws(() => parseArgs(['--trace']), { message: '--trace needs one Scenario id or <bundle>/<name>' });
    assert.throws(() => parseArgs(['--trace', 'focus/03', 'focus/04']), { message: "unexpected 'focus/04' (select Scenarios with -s <values...>)" });
});

test('--trace records an unwatched Fast run of its own Scenario, never a Baseline', () => {
    assert.throws(() => parseArgs(['-s', 'focus', '--trace', 'focus/03']), { message: '--trace selects its own Scenario, so leave out -s' });
    for (const flag of ['-w', '--check', '--save-baseline']) {
        assert.throws(() => parseArgs(['--trace', 'focus/03', flag]), { message: `--trace records an unwatched Fast run, so leave out ${flag}` });
    }
    assert.throws(() => parseArgs(['--trace', 'focus/03', '--pace', 'normal']), { message: '--trace records an unwatched Fast run, so leave out --pace' });
});
