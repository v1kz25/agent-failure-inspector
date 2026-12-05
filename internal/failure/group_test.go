package failure

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

func TestGroupsExactEvidenceWithoutPublishingIt(t *testing.T) {
	codex := readRun(t, fixture(t, "codex"), "0.172.0")
	claude := readRun(t, fixture(t, "claude"), "")
	got := GroupRuns(codex, claude, codex, claude)
	if len(got) != 2 || got[0].Category != CommandExit || got[1].Category != ToolError {
		t.Fatal("se esperaba un grupo por firma observada")
	}
	if members := got[0].Occurrences; len(members) != 2 || members[0].Run != 1 || members[1].Run != 3 || members[1].Ref.Line != 4 {
		t.Fatal("las ocurrencias deben mantener el orden y la procedencia")
	}
	if members := got[1].Occurrences; len(members) != 2 || members[0].Run != 2 || members[1].Run != 4 || members[1].Ref.Block != 1 || members[0].ExitCode != nil {
		t.Fatal("Claude conserva el bloque y la ausencia de código numérico")
	}
	output, err := json.Marshal(got)
	if err != nil || strings.Contains(string(output), "fixture") || strings.Contains(string(output), "Bearer") || strings.Contains(string(output), "Bash") {
		t.Fatal("el diagnóstico contiene evidencia privada")
	}
	if !reflect.DeepEqual(got, GroupRuns(codex, claude, codex, claude)) {
		t.Fatal("la agrupación debe ser determinista")
	}
}

func TestDifferentInputsOutputsCodesOrToolsStaySeparate(t *testing.T) {
	codex := fixture(t, "codex")
	original := readRun(t, codex, "0.172.0")
	for _, variant := range []string{
		strings.ReplaceAll(codex, "fixture-check", "fixture-other"),
		strings.Replace(codex, "fixture.codex.invalid", "fixture.other.invalid", 1),
		strings.Replace(codex, `"exit_code":7`, `"exit_code":9`, 1),
	} {
		if got := GroupRuns(original, readRun(t, variant, "0.172.0")); len(got) != 2 || len(got[0].Occurrences) != 1 || len(got[1].Occurrences) != 1 {
			t.Fatal("la evidencia que difiere no debe agruparse")
		}
	}
	claude := fixture(t, "claude")
	otherTool := strings.ReplaceAll(claude, `"name":"Bash"`, `"name":"fixture-other-tool"`)
	if got := GroupRuns(readRun(t, claude, ""), readRun(t, otherTool, "")); len(got) != 2 {
		t.Fatal("la misma salida de herramientas distintas no identifica una firma")
	}
}

func TestInsufficientEvidenceStaysIndividual(t *testing.T) {
	codex := fixture(t, "codex")
	noOutput := strings.Replace(codex, `"aggregated_output":"fixture error; Bearer fixture.codex.invalid"`, `"aggregated_output":" "`, 1)
	noCode := strings.Replace(codex, `"exit_code":7`, `"exit_code":null`, 1)
	noCall := strings.Replace(codex, `"id":"item_1","type":"command_execution","command":`, `"id":"missing-call","type":"command_execution","command":`, 1)
	for _, variant := range []string{noOutput, noCode, noCall} {
		run := readRun(t, variant, "0.172.0")
		got := GroupRuns(run, run)
		if len(got) != 2 || got[0].Category != Unclassified || got[1].Category != Unclassified || len(got[0].Occurrences) != 1 || len(got[1].Occurrences) != 1 {
			t.Fatal("los fallos incompletos no deben compartir firma")
		}
	}
	run := normalize.Run{Events: []normalize.Event{
		{Kind: normalize.StreamError, Outcome: normalize.Error}, {Kind: normalize.TurnResult, Outcome: normalize.Error},
		{Kind: normalize.ToolResult, Outcome: normalize.Unknown}, {Kind: normalize.ToolResult, Outcome: normalize.Declined},
		{Kind: normalize.APIRetry},
	}}
	if got := GroupRuns(run, run); len(got) != 4 || got[0].Category != StreamError || got[1].Category != TurnError {
		t.Fatal("solo se cuentan resultados con error observado y sus categorías conocidas")
	}
}

func readRun(t *testing.T, data, version string) normalize.Run {
	t.Helper()
	loaded, err := trace.Read(t.Context(), strings.NewReader(data), version)
	if err != nil {
		t.Fatal(err)
	}
	return normalize.FromTrace(*loaded)
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	file := filepath.Join("..", "..", "spikes", "issue-1", "fixtures", name+"-retry.jsonl.fixture")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal("no se pudo leer el fixture de errores")
	}
	return string(data)
}
