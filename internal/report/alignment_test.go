package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/v1kz25/agent-failure-inspector/internal/compare"
	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

const alignmentVersion = "0.174.0-alpha.17"

const syntheticAlignment = `{"type":"thread.started","thread_id":"SYNTH_THREAD_ALIGNMENT"}
{"type":"turn.started"}
{"type":"item.completed","item":{"id":"SYNTH_MSG_FIRST","type":"agent_message","text":"SYNTH_SECRET_ALIGNMENT <img>"}}
{"type":"item.started","item":{"id":"synthetic-call-a","type":"command_execution","command":"synthetic-command-a","status":"in_progress"}}
{"type":"item.completed","item":{"id":"synthetic-call-a","type":"command_execution","command":"synthetic-command-a","status":"completed","exit_code":0,"aggregated_output":"synthetic-output"}}
{"type":"item.completed","item":{"id":"SYNTH_MSG_LAST","type":"agent_message","text":"synthetic-final-message"}}
{"type":"turn.completed","usage":{}}`

func TestCodexAlignmentMatrix(t *testing.T) {
	firstMessage := `{"type":"item.completed","item":{"id":"SYNTH_MSG_FIRST","type":"agent_message","text":"SYNTH_SECRET_ALIGNMENT <img>"}}`
	done := `"status":"completed","exit_code":0`
	failed := `"status":"failed","exit_code":1`
	repeatedCall := `{"type":"item.started","item":{"id":"synthetic-call-retry","type":"command_execution","command":"synthetic-command-a","status":"in_progress"}}
{"type":"item.completed","item":{"id":"synthetic-call-retry","type":"command_execution","command":"synthetic-command-a","status":"failed","exit_code":1,"aggregated_output":"synthetic-output"}}`
	repeatedFailure := strings.Replace(syntheticAlignment, done, failed, 1)
	repeatedFailure = strings.Replace(repeatedFailure, `{"type":"item.completed","item":{"id":"SYNTH_MSG_LAST"`, repeatedCall+"\n"+`{"type":"item.completed","item":{"id":"SYNTH_MSG_LAST"`, 1)
	retryStart := `{"type":"item.started","item":{"id":"synthetic-call-retry"`
	interveningMessage := `{"type":"item.completed","item":{"id":"SYNTH_MSG_BETWEEN","type":"agent_message","text":"synthetic-retry-message"}}`
	interruptedRetry := strings.Replace(repeatedFailure, retryStart, interveningMessage+"\n"+retryStart, 1)
	changedCommand := strings.ReplaceAll(syntheticAlignment, "synthetic-command-a", "synthetic-command-b")
	withoutMessage := strings.Replace(syntheticAlignment, firstMessage+"\n", "", 1)
	badText := strings.Replace(syntheticAlignment, `"SYNTH_SECRET_ALIGNMENT <img>"`, "null", 1)
	newMessageShape := strings.Replace(syntheticAlignment, `"text":"SYNTH_SECRET_ALIGNMENT <img>"`, `"text":"SYNTH_SECRET_ALIGNMENT <img>","future":true`, 1)
	otherItem := strings.Replace(syntheticAlignment, `"agent_message"`, `"mcp_tool_call"`, 1)
	conflictingID := strings.Replace(syntheticAlignment, "SYNTH_MSG_FIRST", "synthetic-call-a", 1)

	for _, tc := range []struct {
		name        string
		right       string
		status      compare.Status
		reason      string
		line        int
		rightRetry  int
		explanation string
	}{
		{"same command, different outcome and retry", repeatedFailure, compare.Divergent, "different-outcome", 5, 1, "Dos resultados alineados muestran estados distintos."},
		{"narration interrupts retry evidence", interruptedRetry, compare.Divergent, "different-outcome", 5, 0, ""},
		{"different commands with equal output", changedCommand, compare.Indeterminate, "unaligned-operations", 4, 0, "La evidencia de las llamadas es insuficiente"},
		{"one side omits optional narration", withoutMessage, compare.Equivalent, "same-observed-results", 0, 0, ""},
		{"malformed narration", badText, compare.Indeterminate, "insufficient-evidence", 3, 0, ""},
		{"unverified extension of narration", newMessageShape, compare.Indeterminate, "insufficient-evidence", 3, 0, ""},
		{"unsupported tool kind", otherItem, compare.Indeterminate, "insufficient-evidence", 3, 0, ""},
		{"message reuses the call ID", conflictingID, compare.Indeterminate, "insufficient-evidence", 4, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left := loadAlignment(t, syntheticAlignment, alignmentVersion)
			right := loadAlignment(t, tc.right, alignmentVersion)
			encoded, _, err := Render(JSON, left, right)
			var report document
			if err != nil || json.Unmarshal(encoded, &report) != nil {
				t.Fatal("se esperaba un informe JSON legible")
			}
			got := report.Comparison
			if got.Status != tc.status || got.Reason != tc.reason || got.RightRetries.Tool != tc.rightRetry {
				t.Fatalf("estado %s, motivo %s, reintentos %d", got.Status, got.Reason, got.RightRetries.Tool)
			}
			if tc.line > 0 && (got.Right == nil || got.Right.Line != tc.line) {
				t.Fatal("el informe perdió la línea de evidencia")
			}
			md, _, err := Render(Markdown, left, right)
			if err != nil || (tc.explanation != "" && !bytes.Contains(md, []byte(tc.explanation))) {
				t.Fatal("falta la explicación segura en Markdown")
			}
			for _, output := range [][]byte{encoded, md} {
				for _, secret := range []string{"SYNTH_SECRET_ALIGNMENT", "SYNTH_THREAD_ALIGNMENT", "SYNTH_MSG_FIRST", "synthetic-command-", "synthetic-output", "<img>"} {
					if bytes.Contains(output, []byte(secret)) {
						t.Fatal("el informe incluye contenido de entrada")
					}
				}
			}
		})
	}
}

func TestCodexNarrationAcrossVersions(t *testing.T) {
	old := loadAlignment(t, syntheticAlignment, "0.172.0")
	if got := compare.Compare(old, old); got.Status != compare.Equivalent {
		t.Fatal("la versión anterior admite la misma forma de mensaje")
	}
	newRun := loadAlignment(t, syntheticAlignment, alignmentVersion)
	if got := compare.Compare(old, newRun); got.Status != compare.Indeterminate || got.Reason != "incompatible-source" {
		t.Fatal("una coincidencia de campos no permite comparar versiones distintas")
	}
	if _, err := trace.Read(t.Context(), strings.NewReader(syntheticAlignment), "0.174.0-alpha.18"); !errors.Is(err, trace.ErrUnsupportedVersion) {
		t.Fatal("una versión alfa vecina debe seguir rechazada")
	}
}

func loadAlignment(t *testing.T, data, version string) normalize.Run {
	t.Helper()
	parsed, err := trace.Read(t.Context(), strings.NewReader(data), version)
	if err != nil {
		t.Fatal(err)
	}
	return normalize.FromTrace(*parsed)
}
