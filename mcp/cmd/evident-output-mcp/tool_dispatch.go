package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

func DispatchToolCall(id any, req map[string]any) {
	params, _ := req["params"].(map[string]any)
	name, _ := params["name"].(string)
	args, _ := params["arguments"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}
	name = canonicalToolName(name)
	if name != "" && !validToolName(name) {
		writeRPC(id, toolError("invalid tool name"))
		return
	}
	tool, ok := Tools.Resolve(name)
	if !ok {
		writeRPC(id, toolError("unknown tool"))
		return
	}
	if msg := rejectUnknownArgs(tool, args); msg != "" {
		writeRPC(id, toolError(msg))
		return
	}
	superviseTool(id, name, deadlineFromArgs(args), func(cancelled *atomic.Bool) {
		tool.Call(id, args, cancelled)
	})
}

func canonicalToolName(name string) string {
	if after, ok := strings.CutPrefix(name, "evident_output."); ok {
		return "evident_output_" + after
	}
	return name
}

func rejectUnknownArgs(tool Tool, args map[string]any) string {
	for key := range args {
		if !tool.allows(key) {
			return "unknown argument field: " + key
		}
	}
	return ""
}

func deadlineFromArgs(args map[string]any) time.Duration {
	ms := intFromArgs(args, deadlineArg)
	if ms <= 0 {
		return defaultToolDeadline
	}
	return time.Duration(ms) * time.Millisecond
}

func intFromArgs(args map[string]any, key string) int {
	v, ok := args[key]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	default:
		return 0
	}
}

func toolError(msg string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": msg}},
		"isError": true,
		"structuredContent": map[string]any{
			"schema": "evident_output.tool_error.v1",
			"error":  msg,
		},
	}
}

func panicError(recovered any) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": "internal tool error (panic contained)"}},
		"isError": true,
		"structuredContent": map[string]any{
			"schema": "evident_output.tool_error.v1",
			"code":   "panic_contained",
			"error":  fmt.Sprint(recovered),
		},
	}
}

func callListGuides(id any, args map[string]any, _ *atomic.Bool) {
	writeRPC(id, toolResult(listGuides(args)))
}

func callGetGuidance(id any, args map[string]any, _ *atomic.Bool) {
	writeRPC(id, toolResult(getGuidance(args)))
}

func callExplain(id any, args map[string]any, _ *atomic.Bool) {
	writeRPC(id, toolResult(explainRule(args)))
}

func callUpdate(id any, args map[string]any, _ *atomic.Bool) {
	handleUpdateTool(id, args)
}
