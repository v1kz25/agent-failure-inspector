package normalize

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

const codexHeader = `{"type":"thread.started","thread_id":"fixture-private-session"}`
const claudeHeader = `{"type":"system","subtype":"init","session_id":"fixture-private-session","claude_code_version":"2.1.332"}`

func TestGoldenRuns(t *testing.T) {
	var golden map[string]json.RawMessage
	if err := json.Unmarshal(readFile(t, filepath.Join("testdata", "runs.golden.json")), &golden); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"codex-ok", "claude-ok", "codex-retry", "claude-retry"} {
		t.Run(name, func(t *testing.T) {
			data := fixture(t, name)
			version := ""
			if strings.HasPrefix(name, "codex") {
				version = "0.172.0"
			}
			if name == "claude-ok" {
				data = strings.Replace(data, `"content":"fixture OK"`, `"is_error":false,"content":"fixture OK"`, 1)
			}
			parsed := read(t, data, version)
			run := FromTrace(*parsed)
			if run.SessionID == "" {
				t.Fatal("se perdió el ID local de sesión")
			}
			var expected bytes.Buffer
			if err := json.Compact(&expected, golden[name]); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if actual, err := json.Marshal(FromTrace(*parsed)); err != nil || !bytes.Equal(actual, expected.Bytes()) {
					t.Fatalf("no coincide el golden de %s", name)
				}
			}
		})
	}
}

func TestMissingOutcomeAndPrivateOutput(t *testing.T) {
	parsed := read(t, fixture(t, "claude-ok"), "")
	run := FromTrace(*parsed)
	result := run.Events[2]
	if result.Outcome != Unknown || result.ExitCode != nil || !result.HasOutput || result.CallRef == nil || result.Tool != "Bash" || run.Events[3].Outcome != OK {
		t.Fatal("un resultado sin marca conserva el resultado del turno por separado")
	}
	if !bytes.Contains(parsed.RawAt(result.Ref.Line), []byte("fixture OK")) {
		t.Fatal("se perdió la referencia a la salida")
	}
	encoded, err := json.Marshal(run)
	if err != nil || bytes.Contains(encoded, []byte("fixture OK")) || bytes.Contains(encoded, []byte(run.SessionID)) || bytes.Contains(encoded, []byte("Bash")) {
		t.Fatal("la representación de diagnóstico expone datos fuente")
	}
}

func TestOutOfOrderAndDuplicateCalls(t *testing.T) {
	parsed := read(t, strings.Join([]string{
		codexHeader,
		command("item.completed", "orphan", "failed", "7"),
		command("item.started", "orphan", "in_progress", "null"),
		command("item.started", "duplicate", "in_progress", "null"),
		command("item.started", "duplicate", "in_progress", "null"),
		command("item.completed", "duplicate", "completed", "0"),
		command("item.completed", "orphan", "completed", "7"),
		command("item.started", "unfinished", "in_progress", "null"),
	}, "\n"), "0.172.0")
	got := FromTrace(*parsed).Events
	for index, want := range map[int][]string{
		1: {"unmatched-result"}, 3: {"overlapping-call", "ambiguous-call-id"}, 4: {"duplicate-call"},
		5: {"unmatched-result"}, 6: {"conflicting-command-result"}, 7: {"missing-result"},
	} {
		if !slices.Equal(got[index].Notes, want) || got[index].Ref.Line != index+1 {
			t.Fatalf("incertidumbre u orden inesperados en el evento %d", index)
		}
	}
	if got[1].CallRef != nil || got[5].CallRef != nil || got[6].Outcome != Unknown || got[6].CallRef == nil || got[6].CallRef.Line != 3 || got[7].PossibleRetryOf != nil {
		t.Fatal("se asoció un resultado sin evidencia o se dedujo un reintento")
	}
	*got[6].ExitCode = 0
	if *parsed.Records[6].Command.ExitCode != 7 {
		t.Fatal("el modelo comparte datos mutables con los registros de entrada")
	}
}

func TestTimestampRetriesAndScope(t *testing.T) {
	loaded := read(t, strings.Join([]string{
		claudeHeader,
		`{"type":"assistant","timestamp":"2030-01-01T10:00:00+02:00","message":{"content":[{"type":"tool_use","id":"a","name":"Bash","input":{}}]}}`,
		`{"type":"system","subtype":"api_retry","attempt":2,"max_retries":4,"retry_delay_ms":300,"error_status":429}`,
		`{"type":"assistant","timestamp":"2030-01-01T07:00:00Z","parent_tool_use_id":"a","message":{"content":[{"type":"tool_use","id":"b","name":"Bash","input":{}}]}}`,
		`{"type":"assistant","timestamp":"fixture-private-time","message":{"content":[{"type":"tool_use","id":"c","name":"Bash","input":{}}]}}`,
		claudeHeader,
		`{"type":"result","is_error":false}`,
	}, "\n"), "")
	got := FromTrace(*loaded).Events
	stamp := time.Date(2030, 1, 1, 8, 0, 0, 0, time.UTC)
	if got[1].Timestamp == nil || *got[1].Timestamp != stamp || got[2].Timestamp != nil || got[3].Ref.Line != 4 || got[3].Timestamp == nil || !got[3].Timestamp.Before(stamp) || got[4].Timestamp != nil {
		t.Fatal("las marcas declaradas no deben cambiar el orden de entrada")
	}
	if got[2].Kind != APIRetry || got[2].Retry == nil || got[2].Retry.Attempt != 2 || got[2].Retry.HTTPStatus == nil || *got[2].Retry.HTTPStatus != 429 || got[2].PossibleRetryOf != nil {
		t.Fatal("el aviso de reintento de API debe tener su propia representación")
	}
	if !slices.Equal(got[3].Notes, []string{"nested-work"}) || !slices.Contains(got[4].Notes, "invalid-timestamp") ||
		!slices.Equal(got[5].Notes, []string{"multiple-session-starts"}) || !slices.Equal(got[6].Notes, []string{"session-scope-unknown"}) {
		t.Fatal("la captura debe preservar el alcance ambiguo e indicar la incertidumbre")
	}
}

func TestConflictingSourceEvidence(t *testing.T) {
	parsed := read(t, strings.Join([]string{
		codexHeader, command("item.started", "a", "in_progress", "null"),
		strings.Replace(command("item.completed", "a", "failed", "7"), "fixture-check", "fixture-other", 1),
	}, "\n"), "0.172.0")
	got := FromTrace(*parsed).Events
	if !slices.Equal(got[1].Notes, []string{"missing-result"}) || got[2].Kind != Gap || !slices.Equal(got[2].Notes, []string{"conflicting-command-input"}) {
		t.Fatal("un ID compartido no basta para enlazar comandos contradictorios")
	}
	parsed = read(t, strings.Join([]string{
		claudeHeader,
		`{"type":"assistant","parent_tool_use_id":[],"message":{"content":[{"type":"tool_use","id":"a","name":"Bash","input":{}}]}}`,
		`{"type":"result","session_id":"fixture-other-session","is_error":false}`,
	}, "\n"), "")
	got = FromTrace(*parsed).Events
	if got[1].Kind != Gap || !slices.Equal(got[1].Notes, []string{"invalid-tool-scope"}) ||
		got[2].Kind != Gap || !slices.Equal(got[2].Notes, []string{"session-id-conflict"}) {
		t.Fatal("la evidencia de otra sesión o alcance inválido debe conservarse como hueco")
	}
}

func TestGapsPreventRetryInference(t *testing.T) {
	loaded := read(t, strings.Join([]string{
		codexHeader, command("item.started", "a", "in_progress", "null"),
		`{"type":"future-canary"}`, command("item.completed", "a", "failed", "7"),
		command("item.started", "b", "in_progress", "null"),
	}, "\n"), "0.172.0")
	got := FromTrace(*loaded).Events
	if got[2].Kind != Gap || got[3].Outcome != Error || got[4].PossibleRetryOf != nil {
		t.Fatal("un hueco intermedio impide inferir reintento")
	}
}

func command(kind, id, status, code string) string {
	return `{"type":"` + kind + `","item":{"id":"` + id + `","type":"command_execution","command":"fixture-check","status":"` + status + `","exit_code":` + code + `}}`
}

func read(t *testing.T, data, version string) *trace.Trace {
	t.Helper()
	parsed, err := trace.Read(t.Context(), strings.NewReader(data), version)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	return string(readFile(t, filepath.Join("..", "..", "spikes", "issue-1", "fixtures", name+".jsonl.fixture")))
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("no se pudo leer el fixture de prueba")
	}
	return data
}
