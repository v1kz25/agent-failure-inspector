// Package jsonl bounds the input and separates physical JSONL records.
package jsonl

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
)

const (
	MaxBytes     = 1 << 20
	MaxLineBytes = 64 << 10
	MaxLines     = 10_000
)

var (
	ErrSize  = errors.New("el fixture supera 1 MiB")
	ErrLines = errors.New("el fixture supera 10000 líneas")
	ErrRead  = errors.New("no se pudo leer el fixture")
)

type Line struct {
	Number     int
	Bytes      []byte
	Terminated bool
	TooLong    bool
}

// Scan calls visit for each physical line. Bytes are borrowed until visit returns.
// Oversize lines are drained with bounded memory. Context is checked between reads.
func Scan(ctx context.Context, input io.Reader, visit func(Line) error) error {
	limited := &io.LimitedReader{R: input, N: MaxBytes + 1}
	reader := bufio.NewReaderSize(limited, MaxLineBytes+2)
	number := 1
	oversize := false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := reader.ReadSlice('\n')
		if limited.N == 0 {
			return ErrSize
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			if !oversize {
				if number > MaxLines {
					return ErrLines
				}
				if err := visit(Line{Number: number, TooLong: true}); err != nil {
					return err
				}
			}
			oversize = true
			continue
		}
		if err != nil && err != io.EOF {
			return ErrRead
		}
		if oversize {
			number++
			oversize = false
		} else if len(data) != 0 {
			if number > MaxLines {
				return ErrLines
			}
			data = bytes.TrimSuffix(data, []byte{'\n'})
			data = bytes.TrimSuffix(data, []byte{'\r'})
			line := Line{Number: number, Terminated: err == nil, TooLong: len(data) > MaxLineBytes}
			if !line.TooLong {
				line.Bytes = data
			}
			if err := visit(line); err != nil {
				return err
			}
			number++
		}
		if err == io.EOF {
			return ctx.Err()
		}
	}
}
