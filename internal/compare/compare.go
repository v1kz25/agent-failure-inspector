// Package compare finds the first difference supported by an ordered pair of traces.
package compare

import "github.com/v1kz25/agent-failure-inspector/internal/normalize"

type Status string

const (
	Equivalent    Status = "equivalent"
	Divergent     Status = "divergent"
	Indeterminate Status = "indeterminate"
)

const (
	ReasonUnalignedOperations = "unaligned-operations"
	ReasonDifferentOutcome    = "different-outcome"
)

type Position struct {
	Left  *normalize.Reference `json:"left,omitempty"`
	Right *normalize.Reference `json:"right,omitempty"`
}

type Retries struct {
	PossibleTool int `json:"possibleTool"`
	API          int `json:"api"`
}

type Offset struct {
	Position
	Millis int64 `json:"millis"`
}

type Timing struct {
	TimestampPairs int     `json:"timestampPairs"`
	Uncertain      bool    `json:"uncertain"`
	FirstOffset    *Offset `json:"firstOffset,omitempty"`
}

type Result struct {
	Status Status `json:"status"`
	Reason string `json:"reason"`
	Position
	MatchedResults int     `json:"matchedResults"`
	LeftRetries    Retries `json:"leftRetries"`
	RightRetries   Retries `json:"rightRetries"`
	Timing         Timing  `json:"timing"`
}

// Compare aligns a common prefix without skipping gaps or guessing operation identity.
func Compare(left, right normalize.Run) Result {
	a, leftRetries := sequence(left.Events)
	b, rightRetries := sequence(right.Events)
	result := Result{Status: Indeterminate, LeftRetries: leftRetries, RightRetries: rightRetries}
	if left.Source != right.Source || left.ProducerVersion != right.ProducerVersion || left.Source == "" || left.ProducerVersion == "" {
		result.Reason = "incompatible-source"
		return result
	}
	var current Position
	var clock elapsedClock
	for i := 0; i < len(a) && i < len(b); i++ {
		x, y := a[i], b[i]
		position := pair(x, y)
		if ambiguous(x) || ambiguous(y) {
			result.Reason, result.Position = "insufficient-evidence", position
			return result
		}
		if x.Kind != y.Kind {
			result.Reason, result.Position = "unaligned-events", position
			return result
		}
		switch x.Kind {
		case normalize.ToolCall:
			if current.Left != nil || x.Tool == "" || x.Tool != y.Tool || x.InputKey == nil || y.InputKey == nil || *x.InputKey != *y.InputKey {
				result.Reason, result.Position = ReasonUnalignedOperations, position
				return result
			}
			current = position
		case normalize.ToolResult, normalize.TurnResult, normalize.StreamError:
			if x.Kind == normalize.ToolResult {
				if !linked(x.CallRef, current.Left) || !linked(y.CallRef, current.Right) {
					result.Reason, result.Position = "unmatched-result", position
					return result
				}
				current = Position{}
			} else if current.Left != nil {
				result.Reason, result.Position = "unfinished-call", position
				return result
			}
			status, reason := compareResult(x, y)
			if status != Equivalent {
				result.Status, result.Reason, result.Position = status, reason, position
				return result
			}
			result.MatchedResults++
			if x.Kind == normalize.StreamError {
				result.Reason, result.Position = "stream-ended", position
				return result
			}
		case normalize.TurnStart:
			if current.Left != nil {
				result.Reason, result.Position = "unfinished-call", position
				return result
			}
		default:
			result.Reason, result.Position = "insufficient-evidence", position
			return result
		}
		clock.observe(x, y, &result.Timing)
	}
	if len(a) != len(b) {
		result.Reason = "different-lengths"
		if len(a) > len(b) {
			result.Left = &a[len(b)].Ref
		} else {
			result.Right = &b[len(a)].Ref
		}
	} else if len(a) == 0 || result.MatchedResults == 0 || current.Left != nil || a[len(a)-1].Kind != normalize.TurnResult {
		result.Reason = "incomplete-prefix"
	} else {
		result.Status, result.Reason = Equivalent, "same-observed-results"
	}
	return result
}

func sequence(events []normalize.Event) ([]normalize.Event, Retries) {
	sequence := make([]normalize.Event, 0, len(events))
	var retries Retries
	for _, event := range events {
		switch event.Kind {
		case normalize.ToolCall:
			if event.PossibleRetryOf != nil {
				retries.PossibleTool++
			}
		case normalize.APIRetry:
			retries.API++
			continue
		case normalize.SessionStart:
			continue
		case normalize.ToolUpdate, normalize.AgentMessage:
			if !ambiguous(event) {
				continue
			}
		}
		sequence = append(sequence, event)
	}
	return sequence, retries
}

func ambiguous(event normalize.Event) bool {
	if event.Kind == normalize.Gap {
		return true
	}
	for _, note := range event.Notes {
		if note != "invalid-timestamp" && note != "conflicting-command-result" && note != "unmatched-result" {
			return true
		}
	}
	return false
}

func pair(a, b normalize.Event) Position {
	return Position{Left: &a.Ref, Right: &b.Ref}
}

func linked(observed, expected *normalize.Reference) bool {
	return observed != nil && expected != nil && *observed == *expected
}

func compareResult(a, b normalize.Event) (Status, string) {
	if !knownOutcome(a.Outcome) || !knownOutcome(b.Outcome) {
		return Indeterminate, "outcome-unavailable"
	}
	if a.Outcome != b.Outcome {
		return Divergent, ReasonDifferentOutcome
	}
	if (a.ExitCode == nil) != (b.ExitCode == nil) {
		return Indeterminate, "exit-code-unavailable"
	}
	if a.ExitCode != nil && *a.ExitCode != *b.ExitCode {
		return Divergent, "different-exit-code"
	}
	return Equivalent, ""
}

func knownOutcome(outcome normalize.Outcome) bool {
	return outcome == normalize.OK || outcome == normalize.Error || outcome == normalize.Declined
}

type elapsedClock struct {
	firstLeft, firstRight int64
	lastLeft, lastRight   int64
}

func (c *elapsedClock) observe(a, b normalize.Event, timing *Timing) {
	for _, event := range []normalize.Event{a, b} {
		for _, note := range event.Notes {
			if note == "invalid-timestamp" {
				timing.Uncertain, timing.FirstOffset = true, nil
			}
		}
	}
	if timing.Uncertain || a.Timestamp == nil || b.Timestamp == nil {
		return
	}
	left, right := a.Timestamp.UnixMilli(), b.Timestamp.UnixMilli()
	if timing.TimestampPairs == 0 {
		c.firstLeft, c.firstRight = left, right
	} else if left < c.lastLeft || right < c.lastRight {
		timing.Uncertain, timing.FirstOffset = true, nil
		return
	} else if delta := (right - c.firstRight) - (left - c.firstLeft); delta != 0 && timing.FirstOffset == nil {
		timing.FirstOffset = &Offset{Position: pair(a, b), Millis: delta}
	}
	timing.TimestampPairs++
	c.lastLeft, c.lastRight = left, right
}
