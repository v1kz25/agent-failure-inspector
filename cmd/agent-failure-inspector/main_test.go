package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		input  string
		code   int
		stdout string
		stderr string
	}{
		{"fixture válido", []string{"check-fixture"}, "{}\n{}\n", 0, "Objetos JSON: 2\n", ""},
		{"fixture inválido", []string{"check-fixture"}, "{\"fixture-cli-canary\":", 1, "", "línea 1: se esperaba un objeto JSON UTF-8\n"},
		{"ayuda", []string{"--help"}, "", 0, usage + "\n", ""},
		{"ruta no aceptada", []string{"check-fixture", "fixture-path-canary"}, "", 2, "", usage + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(t.Context(), tc.args, strings.NewReader(tc.input), &stdout, &stderr); code != tc.code {
				t.Fatalf("código = %d; se esperaba %d", code, tc.code)
			}
			if stdout.String() != tc.stdout || stderr.String() != tc.stderr {
				t.Fatalf("stdout = %q; stderr = %q", stdout.String(), stderr.String())
			}
		})
	}
}
