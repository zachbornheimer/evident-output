package main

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

func toolResult(reply toolReply) any {
	if reply.err != "" {
		return toolError(reply.err)
	}
	body := map[string]any{}
	for key, value := range reply.fields {
		body[key] = value
	}
	body["schema"] = reply.schema
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": reply.summary}},
		"structuredContent": body,
	}
}
