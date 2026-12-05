package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/v1kz25/agent-failure-inspector/internal/fixture"
)

const usage = `agent-failure-inspector

  help
  version
  check-fixture
  compare [--format json|markdown] [--left-version V] [--right-version V] IZQUIERDA DERECHA

check-fixture lee stdin. compare abre archivos locales y escribe el informe por stdout.`

const version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, input io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "compare":
			return runCompare(ctx, args[1:], stdout, stderr)
		case "help", "-h", "--help":
			if len(args) == 1 {
				fmt.Fprintln(stdout, usage)
				return 0
			}
		case "version", "--version":
			if len(args) == 1 {
				fmt.Fprintln(stdout, "agent-failure-inspector", version)
				return 0
			}
		case "check-fixture":
			if len(args) == 1 {
				return runFixture(input, stdout, stderr)
			}
		}
	}
	fmt.Fprintln(stderr, usage)
	return 2
}

func runFixture(input io.Reader, stdout, stderr io.Writer) int {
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
