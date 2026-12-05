//go:build !windows

package main

import "os"

func localPath(path string) (base, suffix string, allowed bool) {
	return "/", path[1:], true
}

func isLink(info os.FileInfo) bool {
	return info.Mode()&os.ModeSymlink != 0
}
