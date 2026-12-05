// Package failure groups observations with the same verified failure evidence.
package failure

import (
	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

type Category string

const (
	CommandExit  Category = "command-exit"
	ToolError    Category = "tool-error"
	TurnError    Category = "turn-error"
	StreamError  Category = "stream-error"
	Unclassified Category = "unclassified-error"
)

type Occurrence struct {
	Run      int                 `json:"run"`
	Ref      normalize.Reference `json:"ref"`
	ExitCode *int32              `json:"exitCode,omitempty"`
}

type Group struct {
	Category    Category     `json:"category"`
	Occurrences []Occurrence `json:"occurrences"`
}

type signature struct {
	format        trace.Format
	version       string
	tool          string
	input, output [32]byte
	exitCode      int32
}

// GroupRuns orders groups by first appearance. A fallback group holds one event.
// A shared signature describes observed evidence, without asserting a shared cause.
func GroupRuns(runs ...normalize.Run) []Group {
	groups := make([]Group, 0)
	index := make(map[signature]int)
	for runIndex, run := range runs {
		for _, event := range run.Events {
			if event.Outcome != normalize.Error {
				continue
			}
			occurrence := Occurrence{Run: runIndex + 1, Ref: event.Ref}
			if event.ExitCode != nil {
				code := *event.ExitCode
				occurrence.ExitCode = &code
			}
			category, key := classify(run, event)
			if key != nil {
				if groupIndex, found := index[*key]; found {
					groups[groupIndex].Occurrences = append(groups[groupIndex].Occurrences, occurrence)
					continue
				}
				index[*key] = len(groups)
			}
			groups = append(groups, Group{Category: category, Occurrences: []Occurrence{occurrence}})
		}
	}
	return groups
}

func classify(run normalize.Run, event normalize.Event) (Category, *signature) {
	switch event.Kind {
	case normalize.TurnResult:
		return TurnError, nil
	case normalize.StreamError:
		return StreamError, nil
	case normalize.ToolResult:
		if event.CallRef == nil || event.Tool == "" || event.InputKey == nil || event.OutputKey == nil || len(event.Notes) > 0 || run.ProducerVersion == "" {
			return Unclassified, nil
		}
		key := signature{format: run.Source, version: run.ProducerVersion, tool: event.Tool, input: *event.InputKey, output: *event.OutputKey}
		switch run.Source {
		case trace.CodexExec:
			if event.Tool == "shell" && event.ExitCode != nil && *event.ExitCode != 0 {
				key.exitCode = *event.ExitCode
				return CommandExit, &key
			}
		case trace.ClaudeStream:
			if event.ExitCode == nil {
				return ToolError, &key
			}
		}
	}
	return Unclassified, nil
}
