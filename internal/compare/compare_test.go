package compare

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

func TestFirstObservableDifference(t *testing.T) {
	for _, test := range []struct {
		source string
		pos    normalize.Reference
	}{
		{"codex", normalize.Reference{Line: 4}},
		{"claude", normalize.Reference{Line: 3, Block: 1}},
	} {
		t.Run(test.source, func(t *testing.T) {
			left := fixtureRun(t, test.source+"-ok")
			right := fixtureRun(t, test.source+"-retry")
			got := Compare(left, right)
			if got.Status != Divergent || got.Reason != "different-outcome" || got.MatchedResults != 0 || !linked(got.Left, &test.pos) || !linked(got.Right, &test.pos) || got.RightRetries.PossibleTool != 1 {
				t.Fatal("no se localizó el primer resultado divergente en ambas fuentes")
			}
			if !reflect.DeepEqual(got, Compare(left, right)) {
				t.Fatal("la comparación debe ser determinista")
			}
			if got := Compare(left, left); got.Status != Equivalent || got.MatchedResults != 2 {
				t.Fatal("la captura equivalente conserva el resultado de herramienta y de turno")
			}
		})
	}
}

func TestAmbiguousAlignment(t *testing.T) {
	left := fixtureRun(t, "codex-ok")
	for _, test := range []struct {
		name   string
		change func(*normalize.Run)
		want   string
	}{
		{"operación reordenada", func(r *normalize.Run) { r.Events[2].InputKey = &[32]byte{99} }, "unaligned-operations"},
		{"evento anterior desconocido", func(r *normalize.Run) { r.Events[2].Kind = normalize.Gap }, "insufficient-evidence"},
		{"llamada sin resultado", func(r *normalize.Run) { r.Events[2].Notes = []string{"missing-result"} }, "insufficient-evidence"},
		{"resultado huérfano", func(r *normalize.Run) { r.Events[3].CallRef = nil }, "unmatched-result"},
		{"resultado sin estado", func(r *normalize.Run) { r.Events[3].Outcome = normalize.Unknown }, "outcome-unavailable"},
		{"código asimétrico", func(r *normalize.Run) { r.Events[3].ExitCode = nil }, "exit-code-unavailable"},
		{"turno extra", func(r *normalize.Run) {
			r.Events = append(r.Events, normalize.Event{Kind: normalize.TurnStart, Ref: normalize.Reference{Line: 7}})
		}, "different-lengths"},
	} {
		t.Run(test.name, func(t *testing.T) {
			right := fixtureRun(t, "codex-ok")
			test.change(&right)
			if got := Compare(left, right); got.Status != Indeterminate || got.Reason != test.want {
				t.Fatalf("estado %s, motivo %s; se esperaba %s", got.Status, got.Reason, test.want)
			}
		})
	}
	if got := Compare(left, fixtureRun(t, "claude-ok")); got.Reason != "incompatible-source" {
		t.Fatal("dos fuentes requieren evidencia de equivalencia antes de alinear")
	}
	left.Events = left.Events[:len(left.Events)-1]
	if got := Compare(left, left); got.Reason != "incomplete-prefix" {
		t.Fatal("la igualdad del prefijo no implica que la captura esté completa")
	}
	left = fixtureRun(t, "codex-retry")
	if got := Compare(left, left); got.Status != Indeterminate || got.MatchedResults != 2 || got.Left == nil || got.Left.Line != 7 || got.LeftRetries.PossibleTool != 1 {
		t.Fatal("alinea la repetición y se detiene en el primer hueco")
	}
	left = fixtureRun(t, "codex-ok")
	left.Events[2] = normalize.Event{Kind: normalize.StreamError, Outcome: normalize.Error, Ref: normalize.Reference{Line: 3}}
	if got := Compare(left, left); got.Status != Indeterminate || got.Reason != "stream-ended" || got.MatchedResults != 1 {
		t.Fatal("un error terminal no permite comparar eventos posteriores")
	}
}

func TestNumericDifferenceAndTiming(t *testing.T) {
	left, right := fixtureRun(t, "codex-retry"), fixtureRun(t, "codex-retry")
	code := int32(9)
	right.Events[3].ExitCode = &code
	if got := Compare(left, right); got.Status != Divergent || got.Reason != "different-exit-code" || got.Right == nil || got.Right.Line != 4 {
		t.Fatal("una diferencia numérica comparable debe conservarse")
	}
	left, right = fixtureRun(t, "claude-ok"), fixtureRun(t, "claude-ok")
	start := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	leftEnd, rightStart, rightEnd := start.Add(time.Second), start.Add(time.Hour), start.Add(time.Hour+1500*time.Millisecond)
	left.Events[1].Timestamp, left.Events[2].Timestamp = &start, &leftEnd
	right.Events[1].Timestamp, right.Events[2].Timestamp = &rightStart, &rightEnd
	got := Compare(left, right)
	if got.Status != Equivalent || got.Timing.FirstOffset == nil || got.Timing.FirstOffset.Millis != 500 || got.Timing.TimestampPairs != 2 || got.Timing.FirstOffset.Left.Line != 3 {
		t.Fatal("el desfase relativo debe mantenerse separado del resultado observable")
	}
	right.Events[2].Timestamp = &start
	if got := Compare(left, right); got.Status != Equivalent || !got.Timing.Uncertain || got.Timing.FirstOffset != nil {
		t.Fatal("el reloj desordenado solo degrada la evidencia temporal")
	}
}

func TestRetryNoticesDoNotRealignTools(t *testing.T) {
	left, right := fixtureRun(t, "claude-ok"), fixtureRun(t, "claude-ok")
	right.Events = append([]normalize.Event{right.Events[0], {Kind: normalize.APIRetry}}, right.Events[1:]...)
	if got := Compare(left, right); got.Status != Equivalent || got.RightRetries.API != 1 || got.RightRetries.PossibleTool != 0 {
		t.Fatal("el aviso de API no debe tratarse como una herramienta nueva")
	}
}

func fixtureRun(t *testing.T, name string) normalize.Run {
	t.Helper()
	file := filepath.Join("..", "..", "spikes", "issue-1", "fixtures", name+".jsonl.fixture")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal("no se pudo leer el fixture de comparación")
	}
	version := "0.172.0"
	if strings.HasPrefix(name, "claude") {
		version = ""
	}
	if name == "claude-ok" {
		data = bytes.Replace(data, []byte(`"content":"fixture OK"`), []byte(`"is_error":false,"content":"fixture OK"`), 1)
	}
	loaded, err := trace.Read(t.Context(), bytes.NewReader(data), version)
	if err != nil {
		t.Fatal(err)
	}
	return normalize.FromTrace(*loaded)
}
