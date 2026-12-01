// Package fixture valida únicamente el encuadre JSONL de los fixtures del núcleo.
package fixture

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

const (
	maxFixtureBytes = 1 << 20
	maxLineBytes    = 64 << 10
	maxLines        = 10_000
)

// CountObjects valida los registros y devuelve su número, sin conservar su contenido.
func CountObjects(input io.Reader) (int, error) {
	limited := &io.LimitedReader{R: input, N: maxFixtureBytes + 1}
	reader := bufio.NewReaderSize(limited, maxLineBytes+2) // espacio para CRLF
	count := 0
	for line := 1; ; line++ {
		data, err := reader.ReadSlice('\n')
		if limited.N == 0 {
			return 0, errors.New("el fixture supera 1 MiB")
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			return 0, fmt.Errorf("línea %d: supera 64 KiB", line)
		}
		if err != nil && err != io.EOF {
			return 0, errors.New("no se pudo leer el fixture")
		}
		if len(data) != 0 {
			if line > maxLines {
				return 0, errors.New("el fixture supera 10000 líneas")
			}
			object, err := checkLine(data, line)
			if err != nil {
				return 0, err
			}
			if object {
				count++
			}
		}
		if err == io.EOF {
			break
		}
	}
	if count == 0 {
		return 0, errors.New("el fixture no contiene objetos JSON")
	}
	return count, nil
}

func checkLine(data []byte, line int) (bool, error) {
	data = bytes.TrimSuffix(data, []byte{'\n'})
	data = bytes.TrimSuffix(data, []byte{'\r'})
	if len(data) > maxLineBytes {
		return false, fmt.Errorf("línea %d: supera 64 KiB", line)
	}
	data = bytes.Trim(data, " \t\r")
	if len(data) == 0 {
		return false, nil
	}
	if data[0] != '{' || !utf8.Valid(data) || !json.Valid(data) {
		return false, fmt.Errorf("línea %d: se esperaba un objeto JSON UTF-8", line)
	}
	return true, nil
}
