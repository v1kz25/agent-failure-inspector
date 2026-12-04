package trace

import "encoding/json"

func classifyCodex(fields object, record *Record) {
	kind := fields.text("type")
	record.State = Incomplete
	switch kind {
	case "":
		return
	case "thread.started":
		record.Type = kind
		if fields.text("thread_id") == "" {
			return
		}
	case "turn.started":
		record.Type = kind
	case "turn.completed":
		record.Type = kind
		if fields.nested("usage") == nil {
			return
		}
	case "turn.failed":
		record.Type = kind
		if fields.nested("error").text("message") == "" {
			return
		}
	case "error":
		record.Type = kind
		if fields.text("message") == "" {
			return
		}
	case "item.started", "item.updated", "item.completed":
		record.Type = kind
		classifyCodexItem(fields.nested("item"), record)
		return
	default:
		record.State = Unknown
		return
	}
	record.State = Recognized
}

func classifyCodexItem(item object, record *Record) {
	id, kind := item.text("id"), item.text("type")
	if id == "" || kind == "" {
		return
	}
	if kind != "command_execution" {
		record.State = Unknown
		return
	}
	status := item.text("status")
	if item.text("command") == "" || status == "" {
		return
	}
	var exitCode *int32
	if raw, present := item["exit_code"]; present && json.Unmarshal(raw, &exitCode) != nil {
		return
	}
	switch status {
	case "in_progress", "completed", "failed", "declined":
		record.Command = &Command{ID: id, Status: status, ExitCode: exitCode}
		record.State = Recognized
	default:
		record.State = Unknown
	}
}
