package trace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/v1kz25/agent-failure-inspector/internal/jsonl"
)

const codexHeader = "{\"type\":\"thread.started\",\"thread_id\":\"fixture-codex\"}\n"
const claudeHeader = "{\"type\":\"system\",\"subtype\":\"init\",\"session_id\":\"fixture-claude\",\"claude_code_version\":\"2.1.332\"}\n"

func TestGoldenTraces(t *testing.T) {
	for _, test := range []struct {
		format        Format
		fixture       string
		declared      string
		unknownLine   int
		malformedLine int
	}{
		{CodexExec, "codex-retry.jsonl.fixture", "0.172.0", 7, 9},
		{ClaudeStream, "claude-retry.jsonl.fixture", "", 6, 8},
	} {
		t.Run(string(test.format), func(t *testing.T) {
			fixture := readTestFile(t, filepath.Join("..", "..", "spikes", "issue-1", "fixtures", test.fixture))
			original := bytes.Clone(fixture)
			trace, err := Read(t.Context(), bytes.NewReader(fixture), test.declared)
			if err != nil {
				t.Fatal(err)
			}
			summary, err := json.Marshal(trace)
			if err != nil {
				t.Fatal(err)
			}
			golden := readTestFile(t, filepath.Join("testdata", string(test.format)+".golden.json"))
			var expected bytes.Buffer
			if err := json.Compact(&expected, golden); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(summary, expected.Bytes()) {
				t.Fatal("los metadatos de la traza no coinciden con el golden")
			}
			raw := trace.RawAt(test.unknownLine)
			line := bytes.Split(fixture, []byte{'\n'})[test.unknownLine-1]
			if !bytes.Equal(raw, bytes.TrimSuffix(line, []byte{'\r'})) || trace.RawAt(test.malformedLine) != nil {
				t.Fatal("se perdió un evento desconocido o se conservó una línea rechazada")
			}
			raw[0] = 'x'
			if trace.RawAt(test.unknownLine)[0] != '{' || !bytes.Equal(fixture, original) {
				t.Fatal("la lectura o la copia de un registro modificó el original")
			}
		})
	}
}

func readTestFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("no se pudo leer el archivo de prueba")
	}
	return data
}

func TestVersionAndFormat(t *testing.T) {
	for _, test := range []struct {
		name, text, version string
		want                error
	}{
		{"versión Codex ausente", codexHeader, "", ErrMissingVersion},
		{"versión Codex desconocida", codexHeader, "fixture-secret-version", ErrUnsupportedVersion},
		{"versión Claude desconocida", strings.Replace(claudeHeader, "2.1.332", "fixture-secret-version", 1), "", ErrUnsupportedVersion},
		{"versión Claude contradictoria", claudeHeader, "fixture-secret-version", ErrVersionConflict},
		{"dos versiones Claude", claudeHeader + strings.Replace(claudeHeader, "2.1.332", "2.1.331", 1), "", ErrVersionConflict},
		{"formato mixto", codexHeader + claudeHeader, "0.172.0", ErrMixedFormats},
		{"rollout de sesión", "{\"type\":\"session_meta\"}\n", "0.172.0", ErrUnknownFormat},
		{"encabezado precedido por JSON dañado", "{fixture-secret\n" + codexHeader, "0.172.0", ErrUnknownFormat},
		{"encabezado ambiguo", "{\"type\":\"fixture-secret\",\"type\":\"thread.started\",\"thread_id\":\"fixture\"}\n", "0.172.0", ErrUnknownFormat},
		{"archivo vacío", " \r\n", "", ErrUnknownFormat},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Read(t.Context(), strings.NewReader(test.text), test.version)
			if got != nil || !errors.Is(err, test.want) || strings.Contains(err.Error(), "fixture-secret") {
				t.Fatal("se esperaba un rechazo de formato o versión sin volcar datos")
			}
		})
	}
}

func TestMalformedLines(t *testing.T) {
	validDepth := `{"type":"future","value":` + strings.Repeat("[", 31) + "0" + strings.Repeat("]", 31) + "}\n"
	tooDeep := `{"type":"future","value":` + strings.Repeat("[", 32) + "0" + strings.Repeat("]", 32) + "}\n"
	input := strings.Join([]string{
		" \r\n", strings.ReplaceAll(codexHeader, "\n", "\r\n"),
		validDepth, tooDeep, "{\"x\":{\"a\":1,\"\\u0061\":2}}\n", "{\"x\":\"\xff\"}\n", "null\n", "{} {}\n",
		strings.Repeat("x", jsonl.MaxLineBytes*2) + "\n", `{"type":"turn.started"}` + "\n", `{"fixture-secret"`,
	}, "")
	got, err := Read(t.Context(), strings.NewReader(input), "0.172.0")
	if err != nil {
		t.Fatal(err)
	}
	want := []Record{
		{Line: 2, State: Recognized, Type: "thread.started"},
		{Line: 3, State: Unknown},
		{Line: 4, State: Malformed, Issue: "depth-exceeded"},
		{Line: 5, State: Malformed, Issue: "duplicate-key"},
		{Line: 6, State: Malformed, Issue: "invalid-utf8"},
		{Line: 7, State: Malformed, Issue: "object-required"},
		{Line: 8, State: Malformed, Issue: "invalid-json"},
		{Line: 9, State: Malformed, Issue: "line-too-large"},
		{Line: 10, State: Recognized, Type: "turn.started"},
		{Line: 11, State: Malformed, Issue: "invalid-final-json"},
	}
	if len(got.Records) != len(want) {
		t.Fatalf("se conservaron %d registros; se esperaban %d", len(got.Records), len(want))
	}
	for index, expected := range want {
		record := got.Records[index]
		if record.Line != expected.Line || record.State != expected.State || record.Issue != expected.Issue || record.Type != expected.Type {
			t.Fatalf("clasificación inesperada en el registro %d", index+1)
		}
	}
}

func TestUnknownContentAndMissingExitCode(t *testing.T) {
	claude := claudeHeader + `{"type":"user","message":{"content":[{"type":"future_secret"},{"type":"tool_result","tool_use_id":"fixture-private-id"}]}}`
	got, err := Read(t.Context(), strings.NewReader(claude), "2.1.332")
	if err != nil {
		t.Fatal(err)
	}
	unknown := got.Records[1]
	if unknown.State != Unknown || unknown.Issue != "unknown-content-block" || len(unknown.Tools) != 1 || unknown.Tools[0].Index != 2 || unknown.Tools[0].IsError != nil {
		t.Fatal("se esperaba un bloque conocido con contexto parcialmente desconocido")
	}
	data, err := json.Marshal(got)
	if err != nil || bytes.Contains(data, []byte("fixture-private-id")) || bytes.Contains(data, []byte("future_secret")) {
		t.Fatal("el diagnóstico contiene datos de entrada")
	}
	command := `{"type":"item.completed","item":{"id":"fixture-private-id","type":"command_execution","command":"fixture-check","status":"completed"}}`
	got, err = Read(t.Context(), strings.NewReader(codexHeader+command), "0.172.0")
	if err != nil || got.Records[1].Command == nil || got.Records[1].Command.ExitCode != nil {
		t.Fatal("el código de salida ausente debería permanecer ausente")
	}
}

func TestReadLimitsAndCancellation(t *testing.T) {
	for _, test := range []struct {
		input string
		want  error
	}{
		{codexHeader + strings.Repeat(" ", jsonl.MaxBytes+1), jsonl.ErrSize},
		{strings.Repeat("\n", jsonl.MaxLines+1), jsonl.ErrLines},
	} {
		if got, err := Read(t.Context(), strings.NewReader(test.input), "0.172.0"); got != nil || !errors.Is(err, test.want) {
			t.Fatal("el límite global debe abortar la lectura")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	reader := strings.NewReader(codexHeader)
	cancel()
	if got, err := Read(ctx, reader, "0.172.0"); got != nil || !errors.Is(err, context.Canceled) || reader.Len() != len(codexHeader) {
		t.Fatal("la cancelación anticipada debe abortar antes de leer")
	}
	if got, err := Read(t.Context(), canaryReader{}, "0.172.0"); got != nil || !errors.Is(err, jsonl.ErrRead) || strings.Contains(err.Error(), "fixture-secret") {
		t.Fatal("un fallo de entrada debe omitir el mensaje del lector")
	}
}

func TestRawCopyRemainsLocalAndRejectedBytesAreUnavailable(t *testing.T) {
	const canary = "SYNTH_SECRET_RAW_COPY"
	record := `{"type":"future","data":"` + canary + `"}`
	parsed, err := Read(t.Context(), strings.NewReader(codexHeader+record+"\n"+`{"invalid":"`+canary), "0.172.0")
	if err != nil {
		t.Fatal(err)
	}
	copy := parsed.RawAt(2)
	if string(copy) != record || len(parsed.RawAt(3)) != 0 {
		t.Fatal("solo los registros con encuadre válido deben tener copia local")
	}
	clear(copy)
	if string(parsed.RawAt(2)) != record {
		t.Fatal("alterar una copia no debe alterar lo que conserva el lector")
	}
	metadata, err := json.Marshal(parsed)
	if err != nil || bytes.Contains(metadata, []byte(canary)) {
		t.Fatal("los metadatos serializados contienen la fuente")
	}
}

type canaryReader struct{}

func (canaryReader) Read([]byte) (int, error) {
	return 0, errors.New("fixture-secret-reader")
}
