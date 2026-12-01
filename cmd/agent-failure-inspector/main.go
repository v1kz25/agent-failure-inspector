package main

import (
	"fmt"
	"io"
	"os"

	"github.com/v1kz25/agent-failure-inspector/internal/fixture"
)

const usage = "Uso: agent-failure-inspector check-fixture (lee un fixture JSONL por stdin)"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, input io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "--help" {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) != 1 || args[0] != "check-fixture" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	count, err := fixture.CountObjects(input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if _, err := fmt.Fprintf(stdout, "Objetos JSON: %d\n", count); err != nil {
		fmt.Fprintln(stderr, "no se pudo escribir el resultado")
		return 1
	}
	return 0
}
