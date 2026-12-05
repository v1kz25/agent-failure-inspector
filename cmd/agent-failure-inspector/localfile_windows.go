package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var getDriveType = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDriveTypeW")

func localPath(path string) (base, suffix string, allowed bool) {
	volume := filepath.VolumeName(path)
	if len(volume) != 2 || volume[1] != ':' || len(path) <= len(volume) || path[len(volume)] != filepath.Separator {
		return "", "", false
	}
	base, suffix = path[:len(volume)+1], path[len(volume)+1:]
	if strings.ContainsRune(suffix, ':') {
		return "", "", false
	}
	root, err := syscall.UTF16PtrFromString(base)
	if err != nil {
		return "", "", false
	}
	drive, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(root)))
	switch drive {
	case 2, 3, 5, 6: // DRIVE_REMOVABLE, DRIVE_FIXED, DRIVE_CDROM, DRIVE_RAMDISK
		return base, suffix, true
	default:
		return "", "", false
	}
}

func isLink(info os.FileInfo) bool {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return !ok || data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
