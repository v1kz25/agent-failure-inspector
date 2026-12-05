const MAX_BYTES = 1024 * 1024;
const MAX_LINE_BYTES = 64 * 1024;
const MAX_LINES = 10_000;
const MAX_DEPTH = 32;
const utf8 = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true });
const codexItems = new Set(['item.started', 'item.updated', 'item.completed']);
const codexCommandStatuses = new Set(['in_progress', 'completed', 'failed', 'declined']);
const secretKey = /^(?:authorization|api[_-]?key|(?:access[_-]?|refresh[_-]?)?token|password|(?:client[_-]?)?secret|private[_-]?key)$/i;

const object = (value) => value !== null && typeof value === 'object' && !Array.isArray(value);
const nonempty = (value) => typeof value === 'string' && value.length > 0;

function exceedsDepth(text) {
  let depth = 0;
  let quoted = false;
  for (let index = 0; index < text.length; index++) {
    const char = text[index];
    if (quoted && char === '\\') index++;
    else if (char === '"') quoted = !quoted;
    else if (!quoted && (char === '{' || char === '[')) {
      depth++;
      if (depth > MAX_DEPTH) return true;
    }
    else if (!quoted && (char === '}' || char === ']')) depth--;
    // JSON.parse comprueba sintaxis. Un cierre inválido no concede profundidad adicional.
    if (depth < 0) return false;
  }
  return false;
}

function decodeLine(bytes, terminated) {
  if (bytes.length > MAX_LINE_BYTES) return { issue: 'line-too-large' };
  let text;
  try {
    text = utf8.decode(bytes);
  } catch {
    return { issue: 'invalid-utf8' };
  }
  if (/^[\t\r ]*$/.test(text)) return {};
  if (exceedsDepth(text)) return { issue: 'depth-exceeded' };
  try {
    const event = JSON.parse(text);
    return object(event) ? { event } : { issue: 'object-required' };
  } catch {
    return { issue: terminated ? 'invalid-json' : 'invalid-final-json' };
  }
}

function identify(event) {
  if (event?.type === 'thread.started' && nonempty(event.thread_id)) return 'codex-exec';
  if (event?.type === 'system' && event.subtype === 'init' &&
      nonempty(event.session_id) && nonempty(event.claude_code_version)) return 'claude-stream';
  return null;
}

function classifyCodex(event) {
  if (event.type === 'thread.started') return nonempty(event.thread_id) ? 'recognized' : 'incomplete';
  if (event.type === 'turn.started') return 'recognized';
  if (event.type === 'turn.completed') return object(event.usage) ? 'recognized' : 'incomplete';
  if (!codexItems.has(event.type)) return 'unknown';
  const item = event.item;
  if (!object(item) || !nonempty(item.type) || !nonempty(item.id)) return 'incomplete';
  if (item.type !== 'command_execution') return 'unknown';
  const validExitCode = item.exit_code == null ||
    (Number.isInteger(item.exit_code) && item.exit_code >= -2147483648 && item.exit_code <= 2147483647);
  if (!nonempty(item.command) || !nonempty(item.status) || !validExitCode) return 'incomplete';
  return codexCommandStatuses.has(item.status) ? 'recognized' : 'unknown';
}

function classifyClaude(event) {
  if (event.type === 'system' && event.subtype === 'init') return identify(event) ? 'recognized' : 'incomplete';
  if (event.type === 'result') return typeof event.is_error === 'boolean' ? 'recognized' : 'incomplete';
  if (event.type !== 'assistant' && event.type !== 'user') return 'unknown';
  const blocks = event.message?.content;
  if (event.type === 'user' && typeof blocks === 'string') return 'unknown';
  if (!Array.isArray(blocks)) return 'incomplete';
  const calls = blocks.filter((block) => block?.type === 'tool_use');
  const results = blocks.filter((block) => block?.type === 'tool_result');
  if (calls.some((call) => !nonempty(call.id) || !nonempty(call.name) || !object(call.input)) ||
      results.some((result) => !nonempty(result.tool_use_id) ||
        (Object.hasOwn(result, 'is_error') && typeof result.is_error !== 'boolean'))) return 'incomplete';
  return calls.length || results.length ? 'recognized' : 'unknown';
}

/** Lee bytes ya acotados por el llamador. Los eventos resultantes siguen siendo datos sensibles. */
export function inspectTrace(bytes) {
  if (bytes.length > MAX_BYTES) throw new Error('file-too-large');
  const entries = [];
  let format = null;
  for (let start = 0, line = 1; start < bytes.length; line++) {
    if (line > MAX_LINES) throw new Error('too-many-lines');
    const newline = bytes.indexOf(10, start);
    const end = newline < 0 ? bytes.length : newline;
    const { event, issue } = decodeLine(bytes.subarray(start, end), newline >= 0);
    start = end + 1;
    if (!event && !issue) continue;
    const signature = identify(event);
    if (entries.length === 0) format = signature;
    else if (format && signature && signature !== format) throw new Error('mixed-formats');
    if (issue) entries.push({ line, issue });
    else {
      let kind = 'unknown';
      if (!nonempty(event.type)) kind = 'incomplete';
      else if (format === 'codex-exec') kind = classifyCodex(event);
      else if (format === 'claude-stream') kind = classifyClaude(event);
      entries.push({ line, kind, event });
    }
  }
  return { format, entries };
}

/** Demostración sobre valores JSON de la prueba, sin exportación ni garantía de anonimización. */
export function redactFixtureValue(value) {
  if (typeof value === 'string') {
    return value
      .replace(/\bBearer[ \t]+[\w.+/~=-]+/gi, 'Bearer [REDACTED]')
      .replace(/\bSYNTH_SECRET_[A-Z0-9_]+\b/gi, '[REDACTED]')
      .replace(/(?:[A-Z]:[\\/]Users[\\/]|\/(?:home|Users)\/)[^\s"'<>]+/gi, '[HOME_PATH]');
  }
  if (Array.isArray(value)) return value.map(redactFixtureValue);
  if (object(value)) {
    return Object.fromEntries(Object.entries(value).map(([key, child]) => [
      key, secretKey.test(key) ? '[REDACTED]' : redactFixtureValue(child),
    ]));
  }
  return value;
}
