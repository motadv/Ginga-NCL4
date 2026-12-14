import test from 'node:test';
import assert from 'node:assert/strict';
import { selectScenarios, skipDisabled } from '../src/scenarios.js';

const scenarios = [
    { id: 'focus/01', name: '01-move-right', bundle: 'focus' },
    { id: 'focus/02', name: '02-move-down', bundle: 'focus' },
    { id: 'set/01', name: '01-move', bundle: 'set' },
    { id: 'switch/01', name: '01-reset', bundle: 'switch' },
];
const ids = (list) => list.map((s) => s.id);

test('with no -s every Scenario runs', () => {
    assert.deepEqual(ids(selectScenarios(scenarios, undefined)), ['focus/01', 'focus/02', 'set/01', 'switch/01']);
});

test('-s matches a Scenario id, a <bundle>/<name> and a whole bundle, each Scenario once and in order', () => {
    assert.deepEqual(ids(selectScenarios(scenarios, ['focus/01', 'focus'])), ['focus/01', 'focus/02']);
    assert.deepEqual(ids(selectScenarios(scenarios, ['switch', 'focus/01', 'focus'])), ['focus/01', 'focus/02', 'switch/01']);
    assert.deepEqual(ids(selectScenarios(scenarios, ['focus/02-move-down'])), ['focus/02']);
    assert.deepEqual(ids(selectScenarios(scenarios, ['focus/move-down', 'set/move'])), ['focus/02', 'set/01']);
});

test('an -s value no Scenario matches fails, naming it', () => {
    assert.throws(() => selectScenarios(scenarios, ['focus/01', 'focsu', 'focus/09']), {
        message: "-s: no Scenario matches 'focsu', 'focus/09' (give an id such as focus/03, a <bundle>/<name>, a bundle or a pattern such as 'tv-*')",
    });
    assert.throws(() => selectScenarios(scenarios, ['tv-*']), { message: "-s: no Scenario matches 'tv-*' (give an id such as focus/03, a <bundle>/<name>, a bundle or a pattern such as 'tv-*')" });
});

test('-s takes a glob over the same ids, names and bundles an exact value matches', () => {
    assert.deepEqual(ids(selectScenarios(scenarios, ['focus/*'])), ['focus/01', 'focus/02']);
    assert.deepEqual(ids(selectScenarios(scenarios, ['*/01'])), ['focus/01', 'set/01', 'switch/01']);
    assert.deepEqual(ids(selectScenarios(scenarios, ['f?cus'])), ['focus/01', 'focus/02']);
    assert.deepEqual(ids(selectScenarios(scenarios, ['*move*'])), ['focus/01', 'focus/02', 'set/01']);
});

test('a disabled Scenario is skipped, even under its bundle, unless -s names it', () => {
    const list = [...scenarios.slice(0, 3), { id: 'set/05', name: '05-animates', bundle: 'set', disabled: 'assigns at once (#307)' }];
    const split = (values) => {
        const { scenarios: run, skipped } = skipDisabled(selectScenarios(list, values), values);
        return [ids(run), ids(skipped)];
    };
    assert.deepEqual(split(undefined), [['focus/01', 'focus/02', 'set/01'], ['set/05']]);
    assert.deepEqual(split(['set']), [['set/01'], ['set/05']]);
    assert.deepEqual(split(['set/05']), [['set/05'], []]);
    assert.deepEqual(split(['set/animates']), [['set/05'], []]);
    assert.deepEqual(split(['s*']), [['set/01'], ['set/05']]);
});
