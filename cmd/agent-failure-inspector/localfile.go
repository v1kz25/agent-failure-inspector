package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var errLocalFile = errors.New("se requiere un archivo local regular y legible, sin enlaces ni dispositivos")

func openTraceFile(path string) (*os.File, error) {
	if path == "" {
		return nil, errLocalFile
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, errLocalFile
	}
	base, suffix, allowed := localPath(absolute)
	if !allowed || suffix == "" {
		return nil, errLocalFile
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, errLocalFile
	}
	defer func() { _ = root.Close() }()
	parts := strings.Split(suffix, string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		info, err := root.Lstat(part)
		if err != nil || !info.IsDir() || isLink(info) {
			return nil, errLocalFile
		}
		next, err := root.OpenRoot(part)
		if err != nil {
			return nil, errLocalFile
		}
		opened, err := next.Stat(".")
		if err != nil || !os.SameFile(info, opened) || isLink(opened) {
			_ = next.Close()
			return nil, errLocalFile
		}
		_ = root.Close()
		root = next
	}
	name := parts[len(parts)-1]
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || isLink(info) {
		return nil, errLocalFile
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, errLocalFile
	}
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) || isLink(opened) {
		_ = file.Close()
		return nil, errLocalFile
	}
	return file, nil
}
