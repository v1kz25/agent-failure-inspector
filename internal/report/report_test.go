package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/v1kz25/agent-failure-inspector/internal/compare"
	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

func TestCanariesAndMarkdownPayloadsStayLocal(t *testing.T) {
	markers := []string{"SYNTH_SECRET_REPORT", `C:\Users\PersonaFicticia\demo`, "https://example.invalid/x", "| nueva columna |", "<img", "[enlace]"}
	canary, err := json.Marshal(strings.Join(markers, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	left := load(t, readFixture(t, "codex-ok"))
	right := load(t, strings.Replace(readFixture(t, "codex-retry"), "fixture.codex.invalid", string(canary[1:len(canary)-1]), 1))
	stamp := time.Date(2030, 1, 2, 14, 8, 1, 0, time.UTC)
	left.Events[2].Timestamp = &stamp
	right.Events[2].Timestamp = &stamp
	for _, format := range []Format{JSON, Markdown} {
		t.Run(string(format), func(t *testing.T) {
			data, status, err := Render(format, left, right)
			if err != nil || status != compare.Divergent || !bytes.Contains(data, []byte("command-exit")) {
				t.Fatal("se esperaba un informe con evidencia de divergencia")
			}
			for _, marker := range append(markers, "2030-01-02", "aggregated_output", "fixture-check", right.SessionID) {
				if marker != "" && bytes.Contains(data, []byte(marker)) {
					t.Fatal("el informe incluye contenido de entrada")
				}
			}
			if repeat, _, _ := Render(format, left, right); !bytes.Equal(data, repeat) {
				t.Fatal("el informe debe ser determinista")
			}
			if format == JSON && (!json.Valid(data) || !bytes.Contains(data, []byte(`"line": 4`))) {
				t.Fatal("la salida debe ser JSON válido y conservar la posición")
			}
			if format == Markdown && (!bytes.Contains(data, []byte("línea 4")) || bytes.Contains(data, []byte("]("))) {
				t.Fatal("se perdió la procedencia o se introdujo un enlace")
			}
		})
	}
}

func TestRejectsUnknownInputWithoutWritingOrEchoing(t *testing.T) {
	good := load(t, readFixture(t, "codex-ok"))
	const unsafe = "fixture-secret-invalid-<http://example.invalid>"
	for _, test := range []struct {
		format Format
		change func(*normalize.Run)
		want   error
	}{
		{Format(unsafe), func(*normalize.Run) {}, ErrFormat},
		{JSON, func(run *normalize.Run) { run.ProducerVersion = unsafe }, ErrSource},
		{Markdown, func(run *normalize.Run) { run.Source = trace.Format(unsafe) }, ErrSource},
		{JSON, func(run *normalize.Run) { run.SchemaVersion++ }, ErrSource},
	} {
		bad := good
		test.change(&bad)
		if data, status, err := Render(test.format, good, bad); data != nil || status != "" || !errors.Is(err, test.want) || strings.Contains(err.Error(), unsafe) {
			t.Fatal("la entrada desconocida debe fallar sin datos ni salida parcial")
		}
	}
}

func TestUncertaintyAndEmptyGroupsRemainVisible(t *testing.T) {
	run := load(t, readFixture(t, "codex-ok"))
	encoded, status, err := Render(JSON, run, run)
	if err != nil || status != compare.Equivalent || !bytes.Contains(encoded, []byte(`"failures": []`)) {
		t.Fatal("una comparación sin errores debe producir una lista vacía")
	}
	run.Events[2].Kind = normalize.Gap
	encoded, status, err = Render(JSON, run, run)
	if err != nil || status != compare.Indeterminate || !bytes.Contains(encoded, []byte(`"reason": "insufficient-evidence"`)) {
		t.Fatal("el informe debe mostrar la incertidumbre de la comparación")
	}
}

func readFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "spikes", "issue-1", "fixtures", name+".jsonl.fixture"))
	if err != nil {
		t.Fatal("no se pudo leer el fixture de exportación")
	}
	return string(data)
}

func load(t *testing.T, data string) normalize.Run {
	t.Helper()
	parsed, err := trace.Read(t.Context(), strings.NewReader(data), "0.172.0")
	if err != nil {
		t.Fatal(err)
	}
	return normalize.FromTrace(*parsed)
}
