/** @typedef {{line: number, block?: number}} Reference */
/** @typedef {{ref: Reference, timestamp: string | null}} Evidence */
/** @typedef {Evidence & {kind: 'call', id: string, tool: string, operation: string}} Call */
/** @typedef {Evidence & {kind: 'result', callId: string, outcome: 'ok' | 'error' | 'unknown', exitCode: number | null}} Result */
/** @typedef {Evidence & {kind: 'gap'}} Gap */
/** @typedef {{source: 'codex-exec' | 'claude-stream', producerVersion: string | null, complete: boolean, observations: (Call | Result | Gap)[]}} Run */
/** @typedef {Call & {possibleRetryOf: Reference | null}} ObservedCall */
/** @typedef {{kind: 'gap', ref: Reference | null, reason: string}} ObservedGap */

/**
 * @param {Call} left
 * @param {Call} right
 */
function sameOperation(left, right) {
  return left.tool === right.tool && left.operation === right.operation;
}

/**
 * Inspecciona un carril secuencial dispuesto en orden de fuente.
 * @param {Run} run
 * @returns {Generator<ObservedCall | Result | ObservedGap, void>}
 */
export function* observeRun(run) {
  /** @type {Call | null} */
  let pending = null;
  /** @type {Call | null} */
  let lastError = null;
  const seenIds = new Set();
  for (const event of run.observations) {
    if (event.kind === 'gap') {
      yield { kind: 'gap', ref: event.ref, reason: 'coverage-gap' };
      return;
    }
    if (event.kind === 'call') {
      if (seenIds.has(event.id) || pending) {
        yield { kind: 'gap', ref: event.ref, reason: pending ? 'overlapping-calls' : 'duplicate-call-id' };
        return;
      }
      seenIds.add(event.id);
      pending = event;
      yield { ...event, possibleRetryOf: lastError && sameOperation(lastError, event) ? lastError.ref : null };
      continue;
    }
    if (!pending || event.callId !== pending.id) {
      yield { kind: 'gap', ref: event.ref, reason: 'unmatched-result' };
      return;
    }
    if ((event.outcome !== 'ok' && event.outcome !== 'error') ||
        (event.exitCode !== null && !Number.isSafeInteger(event.exitCode))) {
      yield { kind: 'gap', ref: event.ref, reason: 'result-unavailable' };
      return;
    }
    lastError = event.outcome === 'error' ? pending : null;
    pending = null;
    yield event;
  }
  if (pending) yield { kind: 'gap', ref: pending.ref, reason: 'missing-result' };
  else if (!run.complete) yield { kind: 'gap', ref: null, reason: 'incomplete-run' };
}

/** @param {ObservedCall | Result | ObservedGap | undefined} signal */
function location(signal) {
  if (!signal?.ref) return null;
  const { line, block } = signal.ref;
  return block === undefined ? { line } : { line, block };
}

/**
 * Compara el prefijo sustentado por evidencia de ambas ejecuciones.
 * @param {Run} leftRun
 * @param {Run} rightRun
 */
export function compareRuns(leftRun, rightRun) {
  const leftSignals = observeRun(leftRun);
  const rightSignals = observeRun(rightRun);
  let matchedResults = 0;
  for (;;) {
    const leftNext = leftSignals.next();
    const rightNext = rightSignals.next();
    const left = leftNext.done ? undefined : leftNext.value;
    const right = rightNext.done ? undefined : rightNext.value;
    const position = { matchedResults, left: location(left), right: location(right) };
    if (!left && !right) {
      if (matchedResults === 0) return { status: 'indeterminate', reason: 'no-comparable-results', ...position };
      return { status: 'equivalent', reason: 'same-observed-results', ...position };
    }
    if (left?.kind === 'gap' || right?.kind === 'gap') {
      return {
        status: 'indeterminate', reason: 'insufficient-evidence', ...position,
        leftIssue: left?.kind === 'gap' ? left.reason : null,
        rightIssue: right?.kind === 'gap' ? right.reason : null,
      };
    }
    if (!left || !right) return { status: 'indeterminate', reason: 'different-lengths', ...position };
    if (left.kind === 'call' && right.kind === 'call' && sameOperation(left, right)) continue;
    if (left.kind !== 'result' || right.kind !== 'result') {
      return { status: 'indeterminate', reason: 'unaligned-calls', ...position };
    }
    if (left.outcome !== right.outcome) return { status: 'divergent', reason: 'different-outcome', ...position };
    if ((left.exitCode === null) !== (right.exitCode === null)) {
      return { status: 'indeterminate', reason: 'exit-code-unavailable', ...position };
    }
    if (left.exitCode !== right.exitCode) return { status: 'divergent', reason: 'different-exit-code', ...position };
    matchedResults++;
  }
}
