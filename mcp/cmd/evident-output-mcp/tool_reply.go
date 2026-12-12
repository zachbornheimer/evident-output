package main

import "sync/atomic"

// callCancelled is the call the stdio loop is serving. writeRPC refuses it
// once the soft deadline passes, so a handler cannot emit a late result.
var callCancelled atomic.Pointer[atomic.Bool]

type toolReply struct {
	summary string
	schema  string
	fields  map[string]any
	err     string
}

func replyFact(schema, summary string, fields map[string]any) toolReply {
	return toolReply{schema: schema, summary: summary, fields: fields}
}

func replyError(message string) toolReply {
	return toolReply{err: message}
}

func writeToolReply(id any, reply toolReply) {
	if reply.err != "" {
		writeRPC(id, toolError(reply.err))
		return
	}
	body := map[string]any{"schema": reply.schema}
	for key, value := range reply.fields {
		body[key] = value
	}
	writeRPC(id, map[string]any{
		"content":           []map[string]any{{"type": "text", "text": reply.summary}},
		"structuredContent": body,
	})
}
