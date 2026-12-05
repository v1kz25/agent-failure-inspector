package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestCommandProcess(t *testing.T) {
	work := t.TempDir()
	left := copyFixture(t, work, "codex-ok")
	right := copyFixture(t, work, "codex-retry")
	other := copyFixture(t, work, "claude-ok")
	claudeRetry := copyFixture(t, work, "claude-retry")
	newClaude := filepath.Join(work, "fixture-cli-secret-claude.jsonl")
	updated := bytes.Replace(fileBytes(t, claudeRetry), []byte("2.1.332"), []byte("2.1.334"), 1)
	if err := os.WriteFile(newClaude, updated, 0600); err != nil {
		t.Fatal(err)
	}
	invalid := filepath.Join(work, "fixture-private-path.jsonl")
	if err := os.WriteFile(invalid, []byte("{fixture-cli-secret"), 0600); err != nil {
		t.Fatal(err)
	}
	before := fileBytes(t, right)
	for _, test := range []struct {
		name           string
		args           []string
		code           int
		stdout, stderr string
		json           bool
	}{
		{"ayuda", []string{"help"}, 0, "compare", "", false},
		{"versión", []string{"version"}, 0, "agent-failure-inspector dev", "", false},
		{"equivalente", []string{"compare", "--left-version", "0.172.0", "--right-version", "0.172.0", left, left}, 0, `"status": "equivalent"`, "", true},
		{"divergente JSON", []string{"compare", "--left-version", "0.172.0", "--right-version", "0.172.0", left, right}, 1, `"status": "divergent"`, "", true},
		{"divergente Markdown", []string{"compare", "--format", "markdown", "--left-version", "0.172.0", "--right-version", "0.172.0", left, right}, 1, "**divergent**", "", false},
		{"indeterminado", []string{"compare", "--left-version", "0.172.0", left, other}, 3, `"status": "indeterminate"`, "", true},
		{"formato de salida desconocido", []string{"compare", "--format", "fixture-cli-secret", left, right}, 2, "", "compare", false},
		{"bandera desconocida", []string{"compare", "--fixture-cli-secret", left, right}, 2, "", "compare", false},
		{"versión ausente", []string{"compare", left, right}, 4, "", "versión del productor Codex", false},
		{"Codex posterior sin verificar", []string{"compare", "--left-version", "0.174.0", left, right}, 4, "", "fuera del subconjunto verificado", false},
		{"Codex preliminar sin verificar", []string{"compare", "--left-version", "0.173.0-alpha.4.1", left, right}, 4, "", "fuera del subconjunto verificado", false},
		{"Claude admitido con huecos", []string{"compare", claudeRetry, claudeRetry}, 3, `"status": "indeterminate"`, "", true},
		{"Claude posterior sin verificar", []string{"compare", claudeRetry, newClaude}, 4, "", "fuera del subconjunto verificado", false},
		{"Claude con versión contradictoria", []string{"compare", "--left-version", "fixture-cli-secret", claudeRetry, claudeRetry}, 4, "", "no coincide con la cabecera", false},
		{"entrada dañada", []string{"compare", "--left-version", "0.172.0", left, invalid}, 4, "", "firma inicial", false},
		{"entrada es directorio", []string{"compare", work, right}, 4, "", "archivo local regular", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, errOut, exit := execute(t, test.args...)
			if exit != test.code || !outputMatches(out, test.stdout) || !outputMatches(errOut, test.stderr) || (test.json && !json.Valid(out)) {
				t.Fatalf("código %d; se esperaba %d y los canales previstos", exit, test.code)
			}
			for _, forbidden := range []string{"fixture-cli-secret", "fixture-private-path", "fixture.codex.invalid", "fixture.claude.invalid", "SYNTH_SECRET_CLAUDE_OPAQUE", work, "fixture-check"} {
				if bytes.Contains(out, []byte(forbidden)) || bytes.Contains(errOut, []byte(forbidden)) {
					t.Fatal("la CLI mostró datos de entrada")
				}
			}
		})
	}
	if !bytes.Equal(before, fileBytes(t, right)) {
		t.Fatal("la CLI modificó una traza")
	}
}

func TestOpenFileRejectsLinkedParentsAndLeaf(t *testing.T) {
	work := t.TempDir()
	file := copyFixture(t, work, "codex-ok")
	for _, test := range []struct{ target, link, suffix string }{
		{file, filepath.Join(work, "file-link"), ""},
		{work, filepath.Join(t.TempDir(), "parent-link"), filepath.Base(file)},
	} {
		if err := os.Symlink(test.target, test.link); err != nil {
			t.Skip("el entorno no puede crear enlaces simbólicos")
		}
		opened, err := openTraceFile(filepath.Join(test.link, test.suffix))
		if opened != nil {
			_ = opened.Close()
		}
		if !errors.Is(err, errLocalFile) {
			t.Fatal("se aceptó una ruta con enlace")
		}
	}
}

func TestEntryPoint(t *testing.T) {
	if separator := slices.Index(os.Args, "--"); separator >= 0 {
		os.Args = append(os.Args[:1], os.Args[separator+1:]...)
		main()
	}
}

func execute(t *testing.T, args ...string) ([]byte, []byte, int) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), self, append([]string{"-test.run=^TestEntryPoint$", "--"}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err == nil {
		return stdout, stderr.Bytes(), 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout, stderr.Bytes(), exit.ExitCode()
	}
	t.Fatal("no se pudo ejecutar el proceso de prueba")
	return nil, nil, -1
}

func outputMatches(actual []byte, expected string) bool {
	if expected == "" {
		return len(actual) == 0
	}
	return bytes.Contains(actual, []byte(expected))
}

func copyFixture(t *testing.T, dir, name string) string {
	t.Helper()
	base := name + ".jsonl.fixture"
	original := filepath.Join("..", "..", "spikes", "issue-1", "fixtures", base)
	copy := filepath.Join(dir, base)
	if err := os.WriteFile(copy, fileBytes(t, original), 0600); err != nil {
		t.Fatal("no se pudo preparar el fixture local")
	}
	return copy
}

func fileBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("no se pudo abrir la evidencia de prueba")
	}
	return data
}
