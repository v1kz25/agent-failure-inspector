package trace

import (
	"crypto/sha256"
	"encoding/json"
	"time"
)

func classifyClaude(fields object, record *Record) {
	kind := fields.text("type")
	record.EventSessionID = fields.text("session_id")
	record.State = Incomplete
	switch kind {
	case "":
		return
	case "system":
		if fields.text("subtype") == "api_retry" {
			classifyAPIRetry(fields, record)
			return
		}
		if fields.text("subtype") != "init" {
			record.State = Unknown
			return
		}
		record.Type = "system/init"
		if format, _ := identify(fields); format == ClaudeStream {
			record.SessionID = fields.text("session_id")
			record.State = Recognized
		}
	case "result":
		record.Type = kind
		var isError *bool
		if json.Unmarshal(fields["is_error"], &isError) == nil && isError != nil {
			record.State = Recognized
			record.ResultError = isError
		}
	case "assistant", "user":
		record.Type = kind
		if raw, present := fields["parent_tool_use_id"]; present {
			var parent *string
			record.InvalidScope = json.Unmarshal(raw, &parent) != nil || (parent != nil && *parent == "")
			record.Nested = !record.InvalidScope && parent != nil
		}
		if kind == "assistant" {
			if _, present := fields["timestamp"]; present {
				observedAt, err := time.Parse(time.RFC3339Nano, fields.text("timestamp"))
				if err != nil {
					record.InvalidTimestamp = true
				} else {
					utc := observedAt.UTC()
					record.Timestamp = &utc
				}
			}
		}
		message := fields.nested("message")
		if kind == "user" {
			var content *string
			if json.Unmarshal(message["content"], &content) == nil && content != nil {
				record.State = Unknown
				return
			}
		}
		var blocks []json.RawMessage
		if json.Unmarshal(message["content"], &blocks) != nil || blocks == nil {
			return
		}
		classifyClaudeBlocks(blocks, record)
	default:
		record.State = Unknown
	}
}

func classifyClaudeBlocks(blocks []json.RawMessage, record *Record) {
	var tools []ToolBlock
	unknown := false
	for index, raw := range blocks {
		var block object
		if json.Unmarshal(raw, &block) != nil {
			return
		}
		switch kind := block.text("type"); kind {
		case "":
			return
		case "tool_use":
			id, name := block.text("id"), block.text("name")
			if id == "" || name == "" || block.nested("input") == nil {
				return
			}
			tools = append(tools, ToolBlock{Index: index + 1, Type: kind, ID: id, Name: name, InputKey: sha256.Sum256(block["input"])})
		case "tool_result":
			id := block.text("tool_use_id")
			var isError *bool
			if value, present := block["is_error"]; present && (json.Unmarshal(value, &isError) != nil || isError == nil) {
				return
			}
			if id == "" {
				return
			}
			content := block["content"]
			hasOutput := len(content) > 0 && (content[0] == '"' || content[0] == '[')
			var text *string
			_ = json.Unmarshal(content, &text)
			tools = append(tools, ToolBlock{Index: index + 1, Type: kind, ID: id, IsError: isError, HasOutput: hasOutput, OutputKey: textOutputKey(text)})
		case "text", "thinking", "redacted_thinking":
			// These documented blocks carry no tool result.
		default:
			unknown = true
		}
	}
	record.State = Unknown
	record.Tools = tools
	if unknown {
		record.Issue = "unknown-content-block"
	} else if len(tools) > 0 {
		record.State = Recognized
	}
}

func classifyAPIRetry(fields object, record *Record) {
	record.Type = "system/api_retry"
	var attempt, maxRetries, delay *int64
	var status *int
	if json.Unmarshal(fields["attempt"], &attempt) != nil || attempt == nil || *attempt < 1 ||
		json.Unmarshal(fields["max_retries"], &maxRetries) != nil || maxRetries == nil || *maxRetries < 0 ||
		json.Unmarshal(fields["retry_delay_ms"], &delay) != nil || delay == nil || *delay < 0 {
		return
	}
	if raw, present := fields["error_status"]; present && (json.Unmarshal(raw, &status) != nil || (status != nil && (*status < 100 || *status > 599))) {
		return
	}
	record.State = Recognized
	record.Retry = &APIRetry{Attempt: *attempt, MaxRetries: *maxRetries, DelayMillis: *delay, HTTPStatus: status}
}
