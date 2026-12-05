package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/v1kz25/agent-failure-inspector/internal/jsonl"
	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

func FuzzTraceToReport(f *testing.F) {
	const canary = "fixture-fuzz-private"
	codex := strings.Replace(readFixture(f, "codex-retry"), "fixture.codex.invalid", canary, 1)
	claude := strings.Replace(readFixture(f, "claude-retry"), "fixture.claude.invalid", canary, 1)
	f.Add([]byte(codex), "0.172.0")
	f.Add([]byte(claude), "")
	f.Add([]byte("{\"type\":\""+canary+"\""), canary)
	f.Fuzz(func(t *testing.T, data []byte, version string) {
		original := bytes.Clone(data)
		parsed, err := trace.Read(t.Context(), bytes.NewReader(data), version)
		if !bytes.Equal(data, original) {
			t.Fatal("la lectura modificó la entrada")
		}
		if err != nil {
			if parsed != nil || strings.Contains(err.Error(), canary) {
				t.Fatal("una entrada rechazada devolvió información fuente")
			}
			return
		}
		if len(data) > jsonl.MaxBytes || len(parsed.Records) > jsonl.MaxLines {
			t.Fatal("la lectura aceptó una entrada fuera de los límites")
		}
		previous := 0
		for _, row := range parsed.Records {
			if row.Line <= previous || len(parsed.RawAt(row.Line)) > jsonl.MaxLineBytes {
				t.Fatal("se perdió el orden o se conservó una línea demasiado larga")
			}
			previous = row.Line
		}
		run := normalize.FromTrace(*parsed)
		for _, format := range []Format{JSON, Markdown} {
			output, _, err := Render(format, run, run)
			if err != nil || bytes.Contains(output, []byte(canary)) || (format == JSON && !json.Valid(output)) {
				t.Fatal("la exportación no mantuvo el contrato de privacidad o sintaxis")
			}
		}
	})
}
