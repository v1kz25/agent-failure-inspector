package trace

import "encoding/json"

func classifyClaude(fields object, record *Record) {
	kind := fields.text("type")
	record.State = Incomplete
	switch kind {
	case "":
		return
	case "system":
		if fields.text("subtype") != "init" {
			record.State = Unknown
			return
		}
		record.Type = "system/init"
		if format, _ := identify(fields); format == ClaudeStream {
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
			tools = append(tools, ToolBlock{Index: index + 1, Type: kind, ID: id, Name: name})
		case "tool_result":
			id := block.text("tool_use_id")
			var isError *bool
			if value, present := block["is_error"]; present && (json.Unmarshal(value, &isError) != nil || isError == nil) {
				return
			}
			if id == "" {
				return
			}
			tools = append(tools, ToolBlock{Index: index + 1, Type: kind, ID: id, IsError: isError})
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
