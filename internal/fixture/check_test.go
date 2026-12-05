package fixture

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/v1kz25/agent-failure-inspector/internal/jsonl"
)

func TestCountSyntheticFixtures(t *testing.T) {
	for _, tc := range []struct {
		name string
		want int
	}{
		{"codex-ok.jsonl.fixture", 5},
		{"claude-ok.jsonl.fixture", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join("..", "..", "spikes", "issue-1", "fixtures", tc.name)
			file, err := os.Open(path)
			if err != nil {
				t.Fatal("no se pudo abrir el fixture sintético")
			}
			defer file.Close()
			got, err := CountObjects(file)
			if err != nil || got != tc.want {
				t.Fatalf("CountObjects() = %d, %v; se esperaba %d", got, err, tc.want)
			}
		})
	}
}

func TestCountObjects(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   string
		want    int
		wantErr string
	}{
		{"crlf y cola sin LF", " \r\n{}\r\n{\"x\":1}", 2, ""},
		{"solo espacio", " \n\t", 0, "el fixture no contiene objetos JSON"},
		{"cola truncada", "{}\n{\"fixture-canary\":", 0, "línea 2: se esperaba un objeto JSON UTF-8"},
		{"valor escalar", "\n42\n", 0, "línea 2: se esperaba un objeto JSON UTF-8"},
		{"UTF-8 inválido", "{\"x\":\"\xff\"}", 0, "línea 1: se esperaba un objeto JSON UTF-8"},
		{"línea en el máximo", "{}" + strings.Repeat(" ", jsonl.MaxLineBytes-2) + "\r\n", 1, ""},
		{"línea excesiva", "{}" + strings.Repeat(" ", jsonl.MaxLineBytes) + "\n", 0, "línea 1: supera 64 KiB"},
		{"demasiadas líneas", strings.Repeat("\n", jsonl.MaxLines) + "{}", 0, "el fixture supera 10000 líneas"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count, err := CountObjects(strings.NewReader(tc.input))
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr || count != 0 {
					t.Fatalf("CountObjects() = %d, %v; se esperaba %q", count, err, tc.wantErr)
				}
				return
			}
			if err != nil || count != tc.want {
				t.Fatalf("CountObjects() = %d, %v; se esperaba %d", count, err, tc.want)
			}
		})
	}
}

func TestMaxFixtureSize(t *testing.T) {
	line := "{}" + strings.Repeat(" ", jsonl.MaxLineBytes-3) + "\n"
	fixture := strings.Repeat(line, jsonl.MaxBytes/len(line))
	if count, err := CountObjects(strings.NewReader(fixture)); err != nil || count != 16 {
		t.Fatalf("fixture en el límite: %d, %v", count, err)
	}
	if count, err := CountObjects(strings.NewReader(fixture + "\n")); count != 0 || err == nil || err.Error() != "el fixture supera 1 MiB" {
		t.Fatalf("fixture sobre el límite: %d, %v", count, err)
	}
}

type failedReader struct{}

func (failedReader) Read([]byte) (int, error) {
	return 0, errors.New("fixture-reader-canary")
}

func TestInputErrorDoesNotEchoSource(t *testing.T) {
	input := io.MultiReader(strings.NewReader("{}\n"), failedReader{})
	count, err := CountObjects(input)
	if count != 0 || err == nil || err.Error() != "no se pudo leer el fixture" {
		t.Fatalf("CountObjects() = %d, %v", count, err)
	}
}
