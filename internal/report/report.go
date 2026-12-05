// Package report renders a limited diagnostic projection of two local traces.
package report

import (
	"encoding/json"
	"errors"

	"github.com/v1kz25/agent-failure-inspector/internal/compare"
	"github.com/v1kz25/agent-failure-inspector/internal/failure"
	"github.com/v1kz25/agent-failure-inspector/internal/normalize"
	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

type Format string

const (
	JSON     Format = "json"
	Markdown Format = "markdown"
)

var (
	ErrFormat = errors.New("el formato de informe debe ser json o markdown")
	ErrSource = errors.New("el informe requiere dos trazas con fuente, versión y esquema admitidos")
)

type source struct {
	Format  trace.Format `json:"format"`
	Version string       `json:"version"`
	Stats   statistics   `json:"statistics"`
}

type reference struct {
	Line  int `json:"line"`
	Block int `json:"block,omitempty"`
}

type position struct {
	Left  *reference `json:"left,omitempty"`
	Right *reference `json:"right,omitempty"`
}

type occurrence struct {
	Run      int       `json:"run"`
	Ref      reference `json:"ref"`
	ExitCode *int32    `json:"exitCode,omitempty"`
}

type group struct {
	Category    failure.Category `json:"category"`
	Occurrences []occurrence     `json:"occurrences"`
}

type offset struct {
	Millis int64 `json:"millis"`
	position
}

type retryCounts struct {
	Tool int `json:"possibleTool"`
	API  int `json:"api"`
}

type comparison struct {
	Status compare.Status `json:"status"`
	Reason string         `json:"reason"`
	position
	MatchedResults int         `json:"matchedResults"`
	LeftRetries    retryCounts `json:"leftRetries"`
	RightRetries   retryCounts `json:"rightRetries"`
	TimestampPairs int         `json:"timestampPairs"`
	ClockUncertain bool        `json:"clockUncertain"`
	FirstOffset    *offset     `json:"firstOffset,omitempty"`
}

type document struct {
	SchemaVersion int        `json:"schemaVersion"`
	Runs          [2]source  `json:"runs"`
	Comparison    comparison `json:"comparison"`
	Failures      []group    `json:"failures"`
}

// Render omits free text, input paths, identifiers, absolute timestamps and source bytes.
// It returns no output when the format or either producer is unsupported.
func Render(format Format, left, right normalize.Run) ([]byte, compare.Status, error) {
	if format != JSON && format != Markdown {
		return nil, "", ErrFormat
	}
	for _, run := range []normalize.Run{left, right} {
		if run.SchemaVersion != normalize.SchemaVersion || !trace.SupportsVersion(run.Source, run.ProducerVersion) {
			return nil, "", ErrSource
		}
	}
	doc := project(left, right)
	if format == Markdown {
		return markdown(doc), doc.Comparison.Status, nil
	}
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, "", errors.New("no se pudo serializar el informe")
	}
	return append(encoded, '\n'), doc.Comparison.Status, nil
}

func project(left, right normalize.Run) document {
	result := compare.Compare(left, right)
	doc := document{
		SchemaVersion: 1,
		Runs: [2]source{
			{Format: left.Source, Version: left.ProducerVersion, Stats: summarize(left.Events)},
			{Format: right.Source, Version: right.ProducerVersion, Stats: summarize(right.Events)},
		},
		Comparison: comparison{
			Status: result.Status, Reason: result.Reason, position: coordinates(result.Position),
			MatchedResults: result.MatchedResults, TimestampPairs: result.Timing.TimestampPairs, ClockUncertain: result.Timing.Uncertain,
			LeftRetries:  retryCounts{Tool: result.LeftRetries.PossibleTool, API: result.LeftRetries.API},
			RightRetries: retryCounts{Tool: result.RightRetries.PossibleTool, API: result.RightRetries.API},
		},
		Failures: make([]group, 0),
	}
	if timing := result.Timing.FirstOffset; timing != nil {
		doc.Comparison.FirstOffset = &offset{Millis: timing.Millis, position: coordinates(timing.Position)}
	}
	for _, entry := range failure.GroupRuns(left, right) {
		safe := group{Category: entry.Category, Occurrences: make([]occurrence, 0, len(entry.Occurrences))}
		for _, observed := range entry.Occurrences {
			safe.Occurrences = append(safe.Occurrences, occurrence{
				Run: observed.Run, Ref: reference{Line: observed.Ref.Line, Block: observed.Ref.Block}, ExitCode: observed.ExitCode,
			})
		}
		doc.Failures = append(doc.Failures, safe)
	}
	return doc
}

func coordinates(p compare.Position) position {
	return position{Left: copyReference(p.Left), Right: copyReference(p.Right)}
}

func copyReference(ref *normalize.Reference) *reference {
	if ref == nil {
		return nil
	}
	return &reference{Line: ref.Line, Block: ref.Block}
}
