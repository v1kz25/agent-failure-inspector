package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

const clockFixture = `{"type":"system","subtype":"init","claude_code_version":"2.1.332","session_id":"fixture-stats"}
{"type":"assistant","timestamp":"2032-04-05T12:00:00Z","message":{"content":[{"type":"tool_use","id":"a","name":"Bash","input":{"command":"fixture-stats-secret"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"a","is_error":true,"content":"fixture-stats-timeout"}]}}
{"type":"system","subtype":"api_retry","attempt":1,"max_retries":4,"retry_delay_ms":25,"error_status":408}
{"type":"system","subtype":"api_retry","attempt":2,"max_retries":4,"retry_delay_ms":25,"error_status":504}
{"type":"system","subtype":"api_retry","attempt":3,"max_retries":4,"retry_delay_ms":25,"error_status":503}
{"type":"system","subtype":"api_retry","attempt":4,"max_retries":4,"retry_delay_ms":25,"error_status":null}
{"type":"assistant","timestamp":"2032-04-05T12:00:00.250Z","message":{"content":[{"type":"tool_use","id":"b","name":"Bash","input":{"command":"fixture-stats-secret"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"b","is_error":false}]}}
{"type":"result","is_error":false}`

func TestStatisticsFromSyntheticTrace(t *testing.T) {
	run := loadClaude(t, clockFixture)
	encoded, _, err := Render(JSON, run, run)
	var report document
	if err != nil || json.Unmarshal(encoded, &report) != nil {
		t.Fatal("se esperaba un informe JSON legible")
	}
	for _, source := range report.Runs {
		stats := source.Stats
		if stats.ObservedErrors != 1 || stats.APIRetriesWithHTTPStatus != 3 || stats.LimitedCapture ||
			stats.APIHTTPTimeouts == nil || *stats.APIHTTPTimeouts != 2 ||
			stats.ObservedSpanMillis == nil || *stats.ObservedSpanMillis != 250 {
			t.Fatalf("estadísticas inesperadas: %+v", stats)
		}
	}
	if report.Comparison.LeftRetries.API != 4 || report.Comparison.LeftRetries.Tool != 0 {
		t.Fatal("los avisos de API deben mantenerse separados de los reintentos de herramienta")
	}
	markdown, _, err := Render(Markdown, run, run)
	if err != nil || !bytes.Contains(markdown, []byte("| 1 | 1 | 2 | 3 | 250 ms | no indicada |")) {
		t.Fatal("el informe Markdown debe mostrar las estadísticas calculadas")
	}
	for _, output := range [][]byte{encoded, markdown} {
		for _, canary := range []string{"fixture-stats", "fixture-stats-secret", "fixture-stats-timeout", "2032-04-05"} {
			if bytes.Contains(output, []byte(canary)) {
				t.Fatal("las estadísticas revelan contenido de la traza")
			}
		}
	}
}

func TestStatisticsWithInsufficientTimeEvidence(t *testing.T) {
	for _, tc := range []struct {
		name        string
		fixture     string
		wantLimited bool
	}{
		{"missing time", strings.Replace(clockFixture, `"timestamp":"2032-04-05T12:00:00Z",`, "", 1), false},
		{"clock goes backwards", strings.Replace(clockFixture, "12:00:00.250Z", "11:59:59.999Z", 1), false},
		{"span does not fit in duration", strings.Replace(clockFixture, "2032-04-05T12:00:00.250Z", "3032-04-05T12:00:00.250Z", 1), false},
		{"invalid timestamp", strings.Replace(clockFixture, "2032-04-05T12:00:00.250Z", "fixture-invalid", 1), true},
		{"missing terminal event", strings.TrimSuffix(clockFixture, "\n"+`{"type":"result","is_error":false}`), true},
		{"unsupported record", strings.Replace(clockFixture, `{"type":"result","is_error":false}`, `{"type":"unknown-fixture"}`+"\n"+`{"type":"result","is_error":false}`, 1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := loadClaude(t, tc.fixture)
			stats := summarize(run.Events)
			if stats.ObservedSpanMillis != nil || stats.LimitedCapture != tc.wantLimited || stats.ObservedErrors != 1 {
				t.Fatalf("estadísticas inesperadas: %+v", stats)
			}
			data, _, err := Render(JSON, run, run)
			if err != nil || !bytes.Contains(data, []byte(`"observedSpanMillis": null`)) {
				t.Fatal("la ausencia de evidencia temporal debe ser explícita en JSON")
			}
		})
	}
}

func TestStatisticsDistinguishUnknownAndZero(t *testing.T) {
	run := load(t, readFixture(t, "codex-retry"))
	stats := summarize(run.Events)
	if stats.APIHTTPTimeouts != nil || stats.ObservedSpanMillis != nil || !stats.LimitedCapture || stats.ObservedErrors != 1 {
		t.Fatalf("estadísticas inesperadas: %+v", stats)
	}
	data, _, err := Render(Markdown, run, run)
	if err != nil || !bytes.Contains(data, []byte("| 1 | 1 | desconocido | 0 | desconocido | sí |")) {
		t.Fatal("la ausencia de señal debe quedar visible en Markdown")
	}

	input := strings.NewReplacer("12:00:00.250Z", "12:00:00Z", `"error_status":408`, `"error_status":503`, `"error_status":504`, `"error_status":503`).Replace(clockFixture)
	stats = summarize(loadClaude(t, input).Events)
	if stats.ObservedSpanMillis == nil || *stats.ObservedSpanMillis != 0 || stats.APIHTTPTimeouts == nil || *stats.APIHTTPTimeouts != 0 {
		t.Fatalf("el cero observado debe conservarse: %+v", stats)
	}
}

func loadClaude(t *testing.T, data string) normalize.Run {
	t.Helper()
	parsed, err := trace.Read(t.Context(), strings.NewReader(data), "")
	if err != nil {
		t.Fatal(err)
	}
	return normalize.FromTrace(*parsed)
}
