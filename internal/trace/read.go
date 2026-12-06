// Package trace reads the bounded JSONL subsets verified by the format spike.
package trace

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/v1kz25/agent-failure-inspector/internal/jsonl"
)

type Format string

const (
	CodexExec         Format = "codex-exec"
	ClaudeStream      Format = "claude-stream"
	codexVersion             = "0.172.0"
	codexAlphaVersion        = "0.174.0-alpha.17"
	claudeVersion            = "2.1.332"
)

type State string

const (
	Recognized State = "recognized"
	Unknown    State = "unknown"
	Incomplete State = "incomplete"
	Malformed  State = "malformed"
)

var (
	ErrUnknownFormat      = errors.New("firma inicial de traza no reconocida")
	ErrMissingVersion     = errors.New("indique la versión del productor Codex")
	ErrUnsupportedVersion = errors.New("versión del productor fuera del subconjunto verificado")
	ErrVersionConflict    = errors.New("la versión indicada no coincide con la cabecera")
	ErrMixedFormats       = errors.New("la entrada contiene cabeceras de productores distintos")
)

type Command struct {
	ID        string    `json:"-"`
	Status    string    `json:"status"`
	ExitCode  *int32    `json:"exitCode,omitempty"`
	InputKey  [32]byte  `json:"-"`
	HasOutput bool      `json:"-"`
	OutputKey *[32]byte `json:"-"`
}

type ToolBlock struct {
	Index     int       `json:"index"`
	Type      string    `json:"type"`
	ID        string    `json:"-"`
	Name      string    `json:"-"`
	IsError   *bool     `json:"isError,omitempty"`
	InputKey  [32]byte  `json:"-"`
	HasOutput bool      `json:"-"`
	OutputKey *[32]byte `json:"-"`
}

type APIRetry struct {
	Attempt     int64 `json:"attempt"`
	MaxRetries  int64 `json:"maxRetries"`
	DelayMillis int64 `json:"delayMillis"`
	HTTPStatus  *int  `json:"httpStatus,omitempty"`
}

// Record describes observed source fields. An issue contains a fixed code only.
type Record struct {
	Line             int         `json:"line"`
	State            State       `json:"state"`
	Type             string      `json:"type,omitempty"`
	Issue            string      `json:"issue,omitempty"`
	Command          *Command    `json:"command,omitempty"`
	AgentMessageID   string      `json:"-"`
	Tools            []ToolBlock `json:"tools,omitempty"`
	ResultError      *bool       `json:"resultError,omitempty"`
	Retry            *APIRetry   `json:"-"`
	SessionID        string      `json:"-"`
	EventSessionID   string      `json:"-"`
	Timestamp        *time.Time  `json:"-"`
	InvalidTimestamp bool        `json:"-"`
	Nested           bool        `json:"-"`
	InvalidScope     bool        `json:"-"`
}

type Trace struct {
	Format          Format   `json:"format"`
	ProducerVersion string   `json:"producerVersion"`
	Records         []Record `json:"records"`
	raw             map[int][]byte
}

// RawAt returns a copy of a sensitive source record without its line terminator.
// It is for local inspection. Rejected lines have no retained raw bytes.
func (t *Trace) RawAt(line int) []byte {
	return bytes.Clone(t.raw[line])
}

// Read consumes only the supplied reader. Codex requires an externally supplied
// exact producer version. Claude can provide the version in its init record.
func Read(ctx context.Context, input io.Reader, declaredVersion string) (*Trace, error) {
	trace := &Trace{raw: make(map[int][]byte)}
	err := jsonl.Scan(ctx, input, func(line jsonl.Line) error {
		data := bytes.Trim(line.Bytes, " \t\r")
		if len(data) == 0 && !line.TooLong {
			return nil
		}
		fields, issue := readObject(data, line)
		format, version := identify(fields)
		if trace.Format == "" {
			if err := trace.initialize(format, version, declaredVersion); err != nil {
				return err
			}
		} else if format != "" && format != trace.Format {
			return ErrMixedFormats
		} else if format == ClaudeStream && version != trace.ProducerVersion {
			return ErrVersionConflict
		}

		record := Record{Line: line.Number, State: Malformed, Issue: issue}
		if issue == "" {
			trace.raw[line.Number] = bytes.Clone(line.Bytes)
			if trace.Format == CodexExec {
				classifyCodex(fields, &record)
			} else {
				classifyClaude(fields, &record)
			}
		}
		trace.Records = append(trace.Records, record)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if trace.Format == "" {
		return nil, ErrUnknownFormat
	}
	return trace, nil
}

func (t *Trace) initialize(format Format, version, declared string) error {
	switch format {
	case CodexExec:
		if declared == "" {
			return ErrMissingVersion
		}
		version = declared
	case ClaudeStream:
		if declared != "" && declared != version {
			return ErrVersionConflict
		}
	default:
		return ErrUnknownFormat
	}
	if !SupportsVersion(format, version) {
		return ErrUnsupportedVersion
	}
	t.Format, t.ProducerVersion = format, version
	return nil
}

func SupportsVersion(format Format, version string) bool {
	return (format == CodexExec && (version == codexVersion || version == codexAlphaVersion)) ||
		(format == ClaudeStream && version == claudeVersion)
}

func identify(fields object) (Format, string) {
	if fields.text("type") == "thread.started" && fields.text("thread_id") != "" {
		return CodexExec, ""
	}
	if fields.text("type") == "system" && fields.text("subtype") == "init" && fields.text("session_id") != "" {
		if version := fields.text("claude_code_version"); version != "" {
			return ClaudeStream, version
		}
	}
	return "", ""
}

type object map[string]json.RawMessage

func textOutputKey(text *string) *[32]byte {
	if text == nil || strings.TrimSpace(*text) == "" {
		return nil
	}
	key := sha256.Sum256([]byte(*text))
	return &key
}

func (o object) text(key string) string {
	var value string
	_ = json.Unmarshal(o[key], &value)
	return value
}

func (o object) nested(key string) object {
	var value object
	_ = json.Unmarshal(o[key], &value)
	return value
}

func readObject(data []byte, line jsonl.Line) (object, string) {
	if line.TooLong {
		return nil, "line-too-large"
	}
	if !utf8.Valid(data) {
		return nil, "invalid-utf8"
	}
	if data[0] != '{' {
		return nil, "object-required"
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	issue := checkValue(decoder, 0)
	if issue == "" {
		if _, err := decoder.Token(); err != io.EOF {
			issue = "invalid-json"
		}
	}
	if issue == "invalid-json" && !line.Terminated {
		issue = "invalid-final-json"
	}
	if issue != "" {
		return nil, issue
	}
	var fields object
	if json.Unmarshal(data, &fields) != nil {
		return nil, "invalid-json"
	}
	return fields, ""
}

func checkValue(decoder *json.Decoder, depth int) string {
	token, err := decoder.Token()
	if err != nil {
		return "invalid-json"
	}
	delimiter, nested := token.(json.Delim)
	if !nested {
		return ""
	}
	if delimiter != '{' && delimiter != '[' {
		return "invalid-json"
	}
	if depth == 32 {
		return "depth-exceeded"
	}
	var seen map[string]struct{}
	if delimiter == '{' {
		seen = make(map[string]struct{})
	}
	for decoder.More() {
		if seen != nil {
			keyToken, err := decoder.Token()
			key, ok := keyToken.(string)
			if err != nil || !ok {
				return "invalid-json"
			}
			if _, exists := seen[key]; exists {
				return "duplicate-key"
			}
			seen[key] = struct{}{}
		}
		if issue := checkValue(decoder, depth+1); issue != "" {
			return issue
		}
	}
	if _, err := decoder.Token(); err != nil {
		return "invalid-json"
	}
	return ""
}
