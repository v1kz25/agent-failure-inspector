package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRejectsRemoteAndDevicePathsOnWindows(t *testing.T) {
	for _, path := range []string{`\\fixture-share.invalid\share\trace.jsonl`, `\\.\pipe\fixture`, `\\?\C:\trace.jsonl`, `C:\trace.jsonl:hidden`} {
		if _, _, ok := localPath(path); ok {
			t.Fatal("la ruta debe rechazarse antes de abrir un archivo")
		}
	}
}

func TestRejectsDirectoryJunction(t *testing.T) {
	work := t.TempDir()
	local := filepath.Join(work, "source")
	if err := os.Mkdir(local, 0700); err != nil {
		t.Fatal("no se pudo crear el directorio de prueba")
	}
	fixture := copyFixture(t, local, "codex-ok")
	cmd := exec.CommandContext(t.Context(), "cmd.exe", "/d", "/c", "mklink", "/J", "redirect", "source")
	cmd.Dir = work
	if err := cmd.Run(); err != nil {
		t.Skip("el entorno no puede crear puntos de unión de Windows")
	}
	opened, err := openTraceFile(filepath.Join(work, "redirect", filepath.Base(fixture)))
	if opened != nil {
		_ = opened.Close()
	}
	if !errors.Is(err, errLocalFile) {
		t.Fatal("se aceptó una ruta con un punto de unión de Windows")
	}
}
