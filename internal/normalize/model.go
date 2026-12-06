// Package normalize projects validated trace records into ordered observations.
package normalize

import (
	"time"

	"github.com/v1kz25/agent-failure-inspector/internal/trace"
)

const SchemaVersion = 1

type Kind string

const (
	SessionStart Kind = "session-start"
	TurnStart    Kind = "turn-start"
	TurnResult   Kind = "turn-result"
	ToolCall     Kind = "tool-call"
	ToolUpdate   Kind = "tool-update"
	ToolResult   Kind = "tool-result"
	AgentMessage Kind = "agent-message"
	APIRetry     Kind = "api-retry"
	StreamError  Kind = "stream-error"
	Gap          Kind = "gap"
)

type Outcome string

const (
	OK       Outcome = "ok"
	Error    Outcome = "error"
	Unknown  Outcome = "unknown"
	Declined Outcome = "declined"
)

// Reference addresses the source record kept by the trace reader.
type Reference struct {
	Line  int `json:"line"`
	Block int `json:"block,omitempty"`
}

type Retry struct {
	Attempt     int64 `json:"attempt"`
	MaxRetries  int64 `json:"maxRetries"`
	DelayMillis int64 `json:"delayMillis"`
	HTTPStatus  *int  `json:"httpStatus,omitempty"`
}

type Event struct {
	Kind            Kind       `json:"kind"`
	Ref             Reference  `json:"ref"`
	Timestamp       *time.Time `json:"timestamp,omitempty"`
	Outcome         Outcome    `json:"outcome,omitempty"`
	ExitCode        *int32     `json:"exitCode,omitempty"`
	CallRef         *Reference `json:"callRef,omitempty"`
	PossibleRetryOf *Reference `json:"possibleRetryOf,omitempty"`
	HasOutput       bool       `json:"hasOutput,omitempty"`
	Retry           *Retry     `json:"retry,omitempty"`
	Notes           []string   `json:"notes,omitempty"`
	Tool            string     `json:"-"`
	InputKey        *[32]byte  `json:"-"`
	OutputKey       *[32]byte  `json:"-"`
}

type Run struct {
	SchemaVersion   int          `json:"schemaVersion"`
	Source          trace.Format `json:"source"`
	ProducerVersion string       `json:"producerVersion"`
	Events          []Event      `json:"events"`
	SessionID       string       `json:"-"`
}
