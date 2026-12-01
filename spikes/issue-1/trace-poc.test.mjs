import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { inspectTrace, redactFixtureValue } from './trace-poc.mjs';

const fixture = (name) => readFileSync(new URL(`./fixtures/${name}.jsonl.fixture`, import.meta.url));
const inspect = (text) => inspectTrace(Buffer.from(text));
const codexHeader = '{"type":"thread.started","thread_id":"synthetic"}\n';

test('detecta las dos fuentes por contenido, también con CRLF', () => {
  for (const [name, format] of [['codex-ok', 'codex-exec'], ['claude-ok', 'claude-stream']]) {
    const lf = fixture(name).toString('utf8').replace(/\r\n/g, '\n');
    const trace = inspect(lf);
    assert.equal(trace.format, format);
    assert.deepEqual(inspect(lf.replaceAll('\n', '\r\n')), trace);
    assert.ok(trace.entries.every(({ kind }) => kind === 'recognized'));
  }
});

test('Codex conserva estado y código de salida de ambos intentos', () => {
  const [ok, retry] = ['codex-ok', 'codex-retry'].map((name) => inspectTrace(fixture(name)).entries);
  assert.deepEqual(ok[2].event, retry[2].event);
  assert.equal(ok[3].event.item.exit_code, 0);
  assert.equal(retry[3].event.item.id, retry[2].event.item.id);
  assert.equal(retry[3].event.item.exit_code, 7);
  assert.equal(retry[3].event.item.status, 'failed');
  assert.equal(retry[4].event.item.command, retry[2].event.item.command);
  assert.notEqual(retry[4].event.item.id, retry[2].event.item.id);
  assert.equal(retry[5].event.item.id, retry[4].event.item.id);
  assert.equal(retry[5].event.item.exit_code, 0);
});

test('Claude conserva ID, error y texto de salida, y un segundo intento correcto', () => {
  const [ok, retry] = ['claude-ok', 'claude-retry'].map((name) => inspectTrace(fixture(name)).entries);
  const block = (entry) => entry.event.message.content[0];
  assert.deepEqual(block(ok[1]), block(retry[1]));
  assert.equal(block(ok[2]).content, 'fixture OK');
  const error = block(retry[2]);
  assert.equal(error.tool_use_id, block(retry[1]).id);
  assert.equal(error.is_error, true);
  assert.match(error.content, /^Exit code 7\n/);
  assert.equal(Object.hasOwn(error, 'exit_code'), false);
  assert.deepEqual(block(retry[3]).input, block(retry[1]).input);
  assert.notEqual(block(retry[3]).id, block(retry[1]).id);
  assert.equal(block(retry[4]).tool_use_id, block(retry[3]).id);
  assert.equal(block(retry[4]).is_error, false);
});

for (const [name, line] of [['codex-retry', 7], ['claude-retry', 6]]) {
  test(`${name}: conserva el evento desconocido y continúa tras registros dañados`, () => {
    const bytes = fixture(name);
    const before = Buffer.from(bytes);
    const { entries } = inspectTrace(bytes);
    const unknown = entries.find((entry) => entry.line === line);
    assert.equal(unknown.kind, 'unknown');
    assert.deepEqual(unknown.event, JSON.parse(bytes.toString('utf8').split('\n')[line - 1]));
    assert.equal(entries.find((entry) => entry.line === line + 1).kind, 'incomplete');
    assert.deepEqual(entries.find((entry) => entry.line === line + 2), { line: line + 2, issue: 'invalid-json' });
    assert.equal(entries.at(-1).kind, 'recognized');
    assert.deepEqual(bytes, before);
  });
}

test('la redacción de prueba cubre claves anidadas, texto y rutas ficticias', () => {
  for (const [name, line] of [['codex-retry', 7], ['claude-retry', 6]]) {
    const trace = inspectTrace(fixture(name));
    const unknown = trace.entries.find((entry) => entry.line === line);
    const copy = redactFixtureValue(trace);
    const redacted = copy.entries.find((entry) => entry.line === line);
    const output = JSON.stringify(copy);
    assert.doesNotMatch(output, /PersonaFicticia|persona-ficticia|fixture\.(?:codex|claude)\.invalid|fixture-(?:codex|claude)-env-private|SYNTH_SECRET_/);
    assert.match(output, /Bearer \[REDACTED\]/);
    assert.match(output, /\[HOME_PATH\]/);
    assert.equal(redacted.event.details.opaque, '[REDACTED]');
    assert.deepEqual(Object.values(redacted.event.details.env[0]), ['[REDACTED]']);
    assert.deepEqual(redacted.event.details.shape, [true, 3]);
    assert.match(unknown.event.details.opaque, /^SYNTH_SECRET_/);
  }
});

test('un documento sin firma inicial queda sin identificar y se rechaza una mezcla', () => {
  const transcript = '{"type":"session_meta","timestamp":"2030-01-01T00:00:00Z","payload":{"id":"fixture"}}\n';
  assert.equal(inspect(transcript + codexHeader).format, null);
  assert.equal(inspect(codexHeader.replace(',"thread_id":"synthetic"', '')).format, null);
  assert.equal(inspect('').format, null);
  assert.throws(() => inspectTrace(Buffer.concat([Buffer.from(codexHeader), fixture('claude-ok')])), /^Error: mixed-formats$/);
});

test('conserva variantes fuera del subconjunto interpretado', () => {
  const event = { type: 'item.completed', item: { id: 'new', type: 'future_item', extra: 42 } };
  assert.deepEqual(inspect(codexHeader + JSON.stringify(event)).entries[1], { line: 2, kind: 'unknown', event });
  const newStatus = { ...event, item: { id: 'new', type: 'command_execution', command: 'fixture-check', status: 'future_status' } };
  assert.deepEqual(inspect(codexHeader + JSON.stringify(newStatus)).entries[1], { line: 2, kind: 'unknown', event: newStatus });
  const claudeHeader = fixture('claude-ok').toString('utf8').split('\n')[0];
  const user = { type: 'user', message: { role: 'user', content: 'Mensaje ficticio' } };
  assert.deepEqual(inspect(`${claudeHeader}\n${JSON.stringify(user)}`).entries[1], { line: 2, kind: 'unknown', event: user });
});

test('la demostración de redacción deja semántica y datos opacos fuera de los patrones', () => {
  const value = { result: 'contenido privado ficticio', arbitrary: 'b3BhcXVl', exit_code: 0 };
  assert.deepEqual(redactFixtureValue(value), value);
});

test('marca una cola JSON inválida sin volcar el texto y acepta un objeto final completo', () => {
  const invalid = inspect(`${codexHeader}{"type":"SYNTH_SECRET_BROKEN`);
  assert.deepEqual(invalid.entries[1], { line: 2, issue: 'invalid-final-json' });
  assert.equal(inspect(codexHeader.trimEnd()).format, 'codex-exec');
});

test('aplica límites de bytes y líneas sin perder registros posteriores a una línea excesiva', () => {
  assert.throws(() => inspectTrace(Buffer.alloc(1024 * 1024 + 1)), /^Error: file-too-large$/);
  assert.throws(() => inspect(codexHeader + '\n'.repeat(10_000)), /^Error: too-many-lines$/);
  const tail = '{"type":"future","text":"x"}';
  const large = 'x'.repeat(64 * 1024 + 1);
  assert.deepEqual(inspect(`${codexHeader}${large}\n${tail}`).entries.slice(1), [
    { line: 2, issue: 'line-too-large' },
    { line: 3, kind: 'unknown', event: { type: 'future', text: 'x' } },
  ]);
});

test('limita profundidad y trata delimitadores dentro de cadenas como texto', () => {
  const nested = (levels) => `{"type":"future","value":${'['.repeat(levels)}0${']'.repeat(levels)}}`;
  const text = JSON.stringify({ type: 'future', text: '\\"' + '['.repeat(100) });
  const { entries } = inspect(`${codexHeader}${nested(31)}\n${nested(32)}\n${text}`);
  assert.equal(entries[1].kind, 'unknown');
  assert.deepEqual(entries[2], { line: 3, issue: 'depth-exceeded' });
  assert.equal(entries[3].kind, 'unknown');
});

test('sigue después de UTF-8 inválido y valores que no son objetos', () => {
  const { entries } = inspectTrace(Buffer.concat([Buffer.from(codexHeader), Buffer.from([255, 10]), Buffer.from('null\n{}')]));
  assert.deepEqual(entries.slice(1), [
    { line: 2, issue: 'invalid-utf8' },
    { line: 3, issue: 'object-required' },
    { line: 4, kind: 'incomplete', event: {} },
  ]);
});
