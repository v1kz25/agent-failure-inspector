// Package fixture valida únicamente el encuadre JSONL de los fixtures del núcleo.
package fixture

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/v1kz25/agent-failure-inspector/internal/jsonl"
)

// CountObjects valida los registros y devuelve su número, sin conservar su contenido.
func CountObjects(input io.Reader) (int, error) {
	count := 0
	err := jsonl.Scan(context.Background(), input, func(line jsonl.Line) error {
		if line.TooLong {
			return fmt.Errorf("línea %d: supera 64 KiB", line.Number)
		}
		data := bytes.Trim(line.Bytes, " \t\r")
		if len(data) == 0 {
			return nil
		}
		if data[0] != '{' || !utf8.Valid(data) || !json.Valid(data) {
			return fmt.Errorf("línea %d: se esperaba un objeto JSON UTF-8", line.Number)
		}
		count++
		return nil
	})
	if err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, errors.New("el fixture no contiene objetos JSON")
	}
	return count, nil
}
