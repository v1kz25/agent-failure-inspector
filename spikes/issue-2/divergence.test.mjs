import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compareRuns, observeRun } from './divergence.mjs';

const cases = JSON.parse(readFileSync(new URL('./fixtures/comparisons.json', import.meta.url), 'utf8'));
const [equivalent, divergent] = cases;

for (const { name, left, right, expected } of cases) {
  test(name, () => {
    const before = structuredClone([left, right]);
    assert.deepEqual(compareRuns(left, right), expected);
    assert.deepEqual(compareRuns(left, right), expected);
    assert.deepEqual([left, right], before);
  });
}

test('marca una repetición inmediata después de un error como posible reintento', () => {
  const calls = [...observeRun(divergent.right)].filter(({ kind }) => kind === 'call');
  assert.deepEqual(calls.map(({ possibleRetryOf }) => possibleRetryOf), [null, null, { line: 5 }]);
  const changed = structuredClone(divergent.right);
  changed.observations[4].operation = 'another-check';
  assert.equal([...observeRun(changed)][4].possibleRetryOf, null);
});

test('un hueco anterior tiene prioridad sobre una divergencia posterior', () => {
  const right = structuredClone(divergent.right);
  right.observations.splice(2, 0, { kind: 'gap', ref: { line: 4, block: 1 }, timestamp: null });
  assert.deepEqual(compareRuns(divergent.left, right), {
    status: 'indeterminate', reason: 'insufficient-evidence', matchedResults: 1,
    left: { line: 5 }, right: { line: 4, block: 1 }, leftIssue: null, rightIssue: 'coverage-gap',
  });
});

test('expresa un resultado ausente por separado de un resultado sin estado', () => {
  const right = structuredClone(equivalent.right);
  right.observations.pop();
  assert.deepEqual(compareRuns(equivalent.left, right), {
    status: 'indeterminate', reason: 'insufficient-evidence', matchedResults: 0,
    left: { line: 4 }, right: { line: 2, block: 1 }, leftIssue: null, rightIssue: 'missing-result',
  });
  right.observations.push({ ...equivalent.right.observations[1], outcome: 'unknown' });
  assert.equal(compareRuns(equivalent.left, right).rightIssue, 'result-unavailable');
});

test('trata la llamada solapada, el ID duplicado y el resultado huérfano como incertidumbre', () => {
  const [call, result] = equivalent.left.observations;
  const next = { ...call, ref: { line: 5 } };
  for (const [observations, expectation] of [
    [[call, { ...next, id: 'item_2' }, result], 'overlapping-calls'],
    [[call, result, next], 'duplicate-call-id'],
    [[result, call], 'unmatched-result'],
  ]) {
    const outcome = compareRuns({ ...equivalent.left, observations }, equivalent.right);
    assert.equal(outcome.status, 'indeterminate');
    assert.equal(outcome.leftIssue, expectation);
  }
});

test('distingue códigos conocidos distintos y evidencia asimétrica', () => {
  const left = structuredClone(divergent.left);
  const right = structuredClone(divergent.right);
  left.observations[3].outcome = 'error';
  left.observations[3].exitCode = 8;
  assert.equal(compareRuns(left, right).reason, 'different-exit-code');
  left.observations[3].exitCode = null;
  assert.equal(compareRuns(left, right).reason, 'exit-code-unavailable');
});

test('se abstiene ante operaciones no alineables, finales parciales y ausencia de evidencia', () => {
  const right = structuredClone(equivalent.right);
  right.observations[0].operation = 'read-other';
  assert.equal(compareRuns(equivalent.left, right).reason, 'unaligned-calls');
  assert.equal(compareRuns(equivalent.left, { ...equivalent.right, complete: false }).rightIssue, 'incomplete-run');
  const empty = { ...right, observations: [] };
  assert.equal(compareRuns(equivalent.left, empty).reason, 'different-lengths');
  assert.equal(compareRuns(empty, empty).reason, 'no-comparable-results');
});
