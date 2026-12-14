import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { checkScenarios } from '../src/check.js';
import { STEP_TYPES, stepType } from '../src/runner.js';

const guide = await readFile(new URL('../../.claude/skills/e2e/AUTHORING.md', import.meta.url), 'utf8');
const steps = [...guide.matchAll(/```json\n([\s\S]*?)```/g)].map(([, block]) => JSON.parse(block));

test('the authoring guide shows every new step type with valid syntax', () => {
    assert.deepEqual(new Set(steps.map(stepType)), new Set(STEP_TYPES));
    const scenario = { id: 'examples/01', bundle: 'examples', title: 'Examples', tests: 'An editing command (A.3.22.2 p.167).', steps };
    assert.deepEqual(checkScenarios([scenario], {}), []);
});
