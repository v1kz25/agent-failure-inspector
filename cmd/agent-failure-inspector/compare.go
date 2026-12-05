package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/v1kz25/agent-failure-inspector/internal/compare"
	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/report"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

func runCompare(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	options := flag.NewFlagSet("compare", flag.ContinueOnError)
	options.SetOutput(io.Discard)
	formatName := options.String("format", "json", "")
	leftVersion := options.String("left-version", "", "")
	rightVersion := options.String("right-version", "", "")
	parseErr := options.Parse(args)
	if errors.Is(parseErr, flag.ErrHelp) {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	format := report.Format(*formatName)
	if parseErr != nil || options.NArg() != 2 || (format != report.JSON && format != report.Markdown) {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	left, err := loadRun(ctx, options.Arg(0), *leftVersion)
	if err != nil {
		fmt.Fprintf(stderr, "Falló la lectura de la primera traza. %v\n", err)
		return 4
	}
	right, err := loadRun(ctx, options.Arg(1), *rightVersion)
	if err != nil {
		fmt.Fprintf(stderr, "Falló la lectura de la segunda traza. %v\n", err)
		return 4
	}
	data, status, err := report.Render(format, left, right)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 4
	}
	if count, err := stdout.Write(data); err != nil || count != len(data) {
		fmt.Fprintln(stderr, "no se pudo escribir el informe")
		return 4
	}
	switch status {
	case compare.Equivalent:
		return 0
	case compare.Divergent:
		return 1
	default:
		return 3
	}
}

func loadRun(ctx context.Context, path, declaredVersion string) (normalize.Run, error) {
	file, err := openTraceFile(path)
	if err != nil {
		return normalize.Run{}, err
	}
	defer file.Close()
	source, err := trace.Read(ctx, file, declaredVersion)
	if err != nil {
		return normalize.Run{}, err
	}
	return normalize.FromTrace(*source), nil
}
