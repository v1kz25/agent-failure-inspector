package normalize

import "github.com/v1kz25/agent-failure-inspector/internal/trace"

type call struct {
	index    int
	tool     string
	input    [32]byte
	epoch    int
	parallel bool
}

type normalizer struct {
	run            Run
	seen           map[string]struct{}
	pending        map[string]call
	lastError      *call
	ambiguousScope bool
	epoch          int // Changes when the observed sequence no longer supports sequential retry evidence.
}

// FromTrace preserves source order and correlates only earlier calls by local ID.
func FromTrace(source trace.Trace) Run {
	n := normalizer{
		run:     Run{SchemaVersion: SchemaVersion, Source: source.Format, ProducerVersion: source.ProducerVersion, Events: make([]Event, 0, len(source.Records))},
		seen:    make(map[string]struct{}),
		pending: make(map[string]call),
	}
	for _, record := range source.Records {
		n.record(record)
	}
	for _, unresolved := range n.pending {
		event := &n.run.Events[unresolved.index]
		event.Notes = append(event.Notes, "missing-result")
	}
	return n.run
}

func (n *normalizer) record(record trace.Record) {
	switch {
	case record.SessionID != "":
		if n.run.SessionID != "" {
			n.ambiguousScope = true
			n.gap(record, "multiple-session-starts")
			return
		}
		n.run.SessionID = record.SessionID
		n.emit(record, Event{Kind: SessionStart})
	case n.ambiguousScope:
		n.gap(record, "session-scope-unknown")
	case record.EventSessionID != "" && record.EventSessionID != n.run.SessionID:
		n.gap(record, "session-id-conflict")
	case record.InvalidScope:
		n.gap(record, "invalid-tool-scope")
	case record.Nested:
		n.gap(record, "nested-work")
	case record.State != trace.Recognized:
		reason := record.Issue
		if reason == "" {
			reason = string(record.State) + "-record"
		}
		n.gap(record, reason)
	case record.AgentMessageID != "":
		if _, duplicate := n.seen[record.AgentMessageID]; duplicate {
			n.gap(record, "duplicate-item-id")
			return
		}
		n.seen[record.AgentMessageID] = struct{}{}
		n.lastError = nil
		n.emit(record, Event{Kind: AgentMessage})
	case record.Command != nil:
		n.codexCommand(record)
	case len(record.Tools) > 0:
		for _, tool := range record.Tools {
			event := Event{Ref: Reference{Block: tool.Index}, Tool: tool.Name, HasOutput: tool.HasOutput, OutputKey: tool.OutputKey}
			if tool.Type == "tool_use" {
				n.start(record, event, tool.ID, tool.InputKey)
			} else {
				event.Kind = ToolResult
				event.Outcome = reportedOutcome(tool.IsError)
				n.finish(record, event, tool.ID)
			}
		}
	default:
		n.epoch++
		n.lastError = nil
		switch record.Type {
		case "turn.started":
			n.emit(record, Event{Kind: TurnStart})
		case "turn.completed":
			n.emit(record, Event{Kind: TurnResult, Outcome: OK})
		case "turn.failed":
			n.emit(record, Event{Kind: TurnResult, Outcome: Error})
		case "result":
			n.emit(record, Event{Kind: TurnResult, Outcome: reportedOutcome(record.ResultError)})
		case "error":
			n.emit(record, Event{Kind: StreamError, Outcome: Error})
		case "system/api_retry":
			retry := record.Retry
			n.emit(record, Event{Kind: APIRetry, Retry: &Retry{
				Attempt: retry.Attempt, MaxRetries: retry.MaxRetries, DelayMillis: retry.DelayMillis, HTTPStatus: clone(retry.HTTPStatus),
			}})
		default:
			n.gap(record, "unmapped-record")
		}
	}
}

func (n *normalizer) codexCommand(record trace.Record) {
	command := record.Command
	event := Event{Tool: "shell", ExitCode: command.ExitCode}
	if prior, exists := n.pending[command.ID]; record.Type != "item.started" && exists && prior.input != command.InputKey {
		n.gap(record, "conflicting-command-input")
		return
	}
	switch record.Type {
	case "item.started":
		if command.Status != "in_progress" || command.ExitCode != nil {
			n.gap(record, "conflicting-call-state")
			return
		}
		n.start(record, event, command.ID, command.InputKey)
	case "item.updated":
		n.lastError = nil
		event.Kind, event.HasOutput = ToolUpdate, command.HasOutput
		if prior, exists := n.pending[command.ID]; exists {
			ref := n.run.Events[prior.index].Ref
			event.CallRef = &ref
		} else {
			event.Notes = []string{"unmatched-update"}
		}
		n.emit(record, event)
	case "item.completed":
		event.Kind, event.HasOutput = ToolResult, command.HasOutput
		event.OutputKey = command.OutputKey
		event.Outcome = commandOutcome(command)
		if event.Outcome == Unknown {
			event.Notes = []string{"conflicting-command-result"}
		}
		n.finish(record, event, command.ID)
	}
}

func (n *normalizer) start(record trace.Record, event Event, id string, input [32]byte) {
	event.Kind = ToolCall
	event.InputKey = &input
	if _, duplicate := n.seen[id]; duplicate {
		n.epoch++
		event.Notes = append(event.Notes, "duplicate-call")
		if original, pending := n.pending[id]; pending {
			first := &n.run.Events[original.index]
			first.Notes = append(first.Notes, "ambiguous-call-id")
			delete(n.pending, id)
		}
	} else {
		parallel := len(n.pending) != 0
		if parallel {
			n.epoch++
			event.Notes = append(event.Notes, "overlapping-call")
		} else if n.lastError != nil && n.lastError.tool == event.Tool && n.lastError.input == input {
			ref := n.run.Events[n.lastError.index].Ref
			event.PossibleRetryOf = &ref
		}
		n.seen[id] = struct{}{}
		n.pending[id] = call{index: len(n.run.Events), tool: event.Tool, input: input, parallel: parallel, epoch: n.epoch}
	}
	n.lastError = nil
	n.emit(record, event)
}

func (n *normalizer) finish(record trace.Record, event Event, id string) {
	n.lastError = nil
	if prior, exists := n.pending[id]; exists {
		ref := n.run.Events[prior.index].Ref
		event.CallRef, event.Tool = &ref, prior.tool
		event.InputKey = &prior.input
		delete(n.pending, id)
		if event.Outcome == Error && len(n.pending) == 0 && !prior.parallel && prior.epoch == n.epoch {
			n.lastError = &prior
		}
	} else {
		event.Notes = append(event.Notes, "unmatched-result")
	}
	n.emit(record, event)
}

func (n *normalizer) gap(record trace.Record, reason string) {
	n.epoch++
	n.lastError = nil
	n.emit(record, Event{Kind: Gap, Notes: []string{reason}})
}

func (n *normalizer) emit(record trace.Record, event Event) {
	event.Ref.Line = record.Line
	event.Timestamp = clone(record.Timestamp)
	event.ExitCode = clone(event.ExitCode)
	event.OutputKey = clone(event.OutputKey)
	if record.InvalidTimestamp {
		event.Notes = append(event.Notes, "invalid-timestamp")
	}
	n.run.Events = append(n.run.Events, event)
}

func clone[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func reportedOutcome(isError *bool) Outcome {
	if isError == nil {
		return Unknown
	}
	if *isError {
		return Error
	}
	return OK
}

func commandOutcome(command *trace.Command) Outcome {
	code := command.ExitCode
	switch command.Status {
	case "completed":
		if code == nil || *code == 0 {
			return OK
		}
	case "failed":
		if code == nil || *code != 0 {
			return Error
		}
	case "declined":
		if code == nil {
			return Declined
		}
	}
	return Unknown
}
