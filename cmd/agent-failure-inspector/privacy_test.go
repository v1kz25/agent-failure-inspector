package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/v1kz25/agent-failure-inspector/internal/jsonl"
)

const privacyCanary = "SYNTH_SECRET_AUDIT"
const privacyHeader = `{"type":"thread.started","thread_id":"` + privacyCanary + `"}` + "\n"

func TestPrivacyOnInvalidInputsAndLimits(t *testing.T) {
	dir := t.TempDir()
	left := copyFixture(t, dir, "codex-ok")
	for _, tc := range []struct {
		name        string
		input       string
		diagnostic  string
		missingFile bool
	}{
		{"missing input", "", "archivo local regular", true},
		{"unknown header", `{"type":"` + privacyCanary + `"}`, "firma inicial", false},
		{"oversize input", privacyHeader + strings.Repeat("x", jsonl.MaxBytes), "supera 1 MiB", false},
		{"excess physical lines", privacyHeader + strings.Repeat("\n", jsonl.MaxLines), "supera 10000 líneas", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, privacyCanary+".jsonl")
			if !tc.missingFile {
				path = writePrivacyFixture(t, tc.input)
			}
			out, errOut, code := execute(t, "compare", "--left-version", "0.172.0", "--right-version", "0.172.0", left, path)
			if code != 4 || len(out) != 0 || !bytes.Contains(errOut, []byte(tc.diagnostic)) {
				t.Fatal("se esperaba un diagnóstico fijo y ausencia de informe")
			}
			if bytes.Contains(errOut, []byte(privacyCanary)) || bytes.Contains(errOut, []byte(path)) {
				t.Fatal("stderr reveló datos de entrada")
			}
		})
	}
}

func TestPrivacyWithUnreadableRowsAndUnsupportedHTML(t *testing.T) {
	excessDepth := `{"type":"future","value":` + strings.Repeat("[", 32) + `"` + privacyCanary + `"` + strings.Repeat("]", 32) + "}"
	for _, tc := range []struct {
		name string
		row  string
	}{
		{"over-depth row", excessDepth},
		{"oversize row", strings.Repeat("x", jsonl.MaxLineBytes) + privacyCanary},
		{"duplicate key", `{"type":"turn.started","type":"` + privacyCanary + `"}`},
		{"truncated row", `{"type":"` + privacyCanary + `<script>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writePrivacyFixture(t, privacyHeader+tc.row)
			for _, format := range []string{"json", "markdown", "html"} {
				out, errOut, code := execute(t, "compare", "--format", format, "--left-version", "0.172.0", "--right-version", "0.172.0", path, path)
				if format == "html" {
					if code != 2 || len(out) != 0 || len(errOut) == 0 {
						t.Fatal("la salida HTML debe rechazarse")
					}
				} else if code != 3 || !bytes.Contains(out, []byte("insufficient-evidence")) || len(errOut) != 0 {
					t.Fatal("una fila ilegible debe seguir visible como incertidumbre")
				}
				for _, stream := range [][]byte{out, errOut} {
					if bytes.Contains(stream, []byte(privacyCanary)) || bytes.Contains(stream, []byte("<script>")) {
						t.Fatal("la salida reveló datos de entrada")
					}
				}
			}
		})
	}
}

func TestCompareOutputErrorsUseFixedDiagnostic(t *testing.T) {
	path := copyFixture(t, t.TempDir(), "codex-ok")
	args := []string{"compare", "--left-version", "0.172.0", "--right-version", "0.172.0", path, path}
	for _, output := range []privacyWriter{
		func([]byte) (int, error) { return 0, errors.New(privacyCanary) },
		func(data []byte) (int, error) { return len(data) - 1, nil },
	} {
		var stderr bytes.Buffer
		if code := run(t.Context(), args, strings.NewReader(""), output, &stderr); code != 4 || stderr.String() != "no se pudo escribir el informe\n" {
			t.Fatal("un fallo de escritura debe producir un diagnóstico fijo")
		}
	}
}

type privacyWriter func([]byte) (int, error)

func (write privacyWriter) Write(data []byte) (int, error) { return write(data) }

func writePrivacyFixture(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), privacyCanary+".jsonl")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal("no se pudo preparar el fixture sintético")
	}
	return path
}
