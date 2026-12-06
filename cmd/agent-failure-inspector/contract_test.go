package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPublishedCLIContract(t *testing.T) {
	dir := t.TempDir()
	codexOK := copyFixture(t, dir, "codex-ok")
	codexRetry := copyFixture(t, dir, "codex-retry")
	claudeOK := copyFixture(t, dir, "claude-ok")
	claudeRetry := copyFixture(t, dir, "claude-retry")
	for _, tc := range []struct {
		name string
		code int
		args []string
	}{
		{"equivalent", 0, []string{"--left-version", "0.172.0", "--right-version", "0.172.0", codexOK, codexOK}},
		{"divergent", 1, []string{"--left-version", "0.172.0", "--right-version", "0.172.0", codexOK, codexRetry}},
		{"indeterminate", 3, []string{claudeOK, claudeRetry}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, code := execute(t, append([]string{"compare"}, tc.args...)...)
			if code != tc.code || len(errOut) != 0 {
				t.Fatalf("código %d; se esperaba %d y stderr vacío", code, tc.code)
			}
			for _, canary := range []string{"fixture.codex.invalid", "fixture.claude.invalid", "SYNTH_SECRET", "persona-ficticia", dir} {
				if bytes.Contains(out, []byte(canary)) {
					t.Fatal("el informe contiene un canario del fixture")
				}
			}
			published := fileBytes(t, filepath.Join("testdata", "v0.2.0-rc.1-"+tc.name+".json"))
			assertPublishedFields(t, decodeContract(t, out), decodeContract(t, published), "$")
		})
	}
}

func decodeContract(t *testing.T, data []byte) any {
	t.Helper()
	if !json.Valid(data) {
		t.Fatal("se esperaba un único documento JSON válido")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatal("no se pudo leer el informe")
	}
	return value
}

// Older consumers keep their fields and values while ignoring added object properties.
func assertPublishedFields(t *testing.T, got, published any, path string) {
	t.Helper()
	switch want := published.(type) {
	case map[string]any:
		fields, ok := got.(map[string]any)
		if !ok {
			t.Fatalf("%s debe seguir siendo un objeto", path)
		}
		for key, value := range want {
			current, exists := fields[key]
			if !exists {
				t.Fatalf("falta la propiedad publicada %s.%s", path, key)
			}
			assertPublishedFields(t, current, value, path+"."+key)
		}
	case []any:
		items, ok := got.([]any)
		if !ok || len(items) != len(want) {
			t.Fatalf("la lista publicada %s cambió", path)
		}
		for i, value := range want {
			assertPublishedFields(t, items[i], value, fmt.Sprintf("%s[%d]", path, i))
		}
	default:
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("cambió el valor publicado de %s", path)
		}
	}
}
