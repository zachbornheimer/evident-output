package main

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/catalog"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/rules"
)

const (
	uriGuidePrefix     = "evident-output://guides/"
	uriRulePrefix      = "evident-output://rules/"
	uriCommonAPI       = uriGuidePrefix + "common-api"
	uriStream003       = uriRulePrefix + "STREAM-003"
	uriCatalogChecksum = "evident-output://meta/catalog-checksum"
)

func advertisedResources() []map[string]any {
	return []map[string]any{
		{"uri": uriCommonAPI, "name": "common-api", "mimeType": "text/plain"},
		{"uri": uriStream003, "name": "STREAM-003", "mimeType": "application/json"},
		{"uri": uriCatalogChecksum, "name": "catalog-checksum", "mimeType": "text/plain"},
	}
}

func handleResourceRead(id any, req map[string]any) {
	params, _ := req["params"].(map[string]any)
	uri, _ := params["uri"].(string)
	if containsTraversal(uri) {
		writeRPCError(id, -32002, "resource not found: traversal rejected")
		return
	}
	switch {
	case uri == uriCatalogChecksum:
		writeResourceText(id, uri, "text/plain", catalog.Checksum())
	case strings.HasPrefix(uri, uriGuidePrefix):
		readGuide(id, uri, uri[len(uriGuidePrefix):])
	case strings.HasPrefix(uri, uriRulePrefix):
		readRule(id, uri, uri[len(uriRulePrefix):])
	default:
		writeRPCError(id, -32002, "resource not found")
	}
}

func readGuide(id any, uri, guideID string) {
	if guideID == "" || containsTraversal(guideID) {
		writeRPCError(id, -32002, "resource not found")
		return
	}
	found, _ := catalog.Get([]string{guideID})
	if len(found) == 0 {
		writeRPCError(id, -32002, "resource not found")
		return
	}
	writeResourceText(id, uri, "text/plain", found[0].Body)
}

func readRule(id any, uri, ruleID string) {
	if ruleID == "" || containsTraversal(ruleID) {
		writeRPCError(id, -32002, "resource not found")
		return
	}
	if r, ok := rules.Explain(ruleID); ok {
		writeResourceJSON(id, uri, r)
		return
	}
	if r, ok := rules.RetiredRuleByID(ruleID); ok {
		writeResourceJSON(id, uri, map[string]any{"retired": r})
		return
	}
	writeRPCError(id, -32002, "resource not found")
}

func writeResourceText(id any, uri, mime, text string) {
	writeRPC(id, map[string]any{
		"contents": []map[string]any{{
			"uri": uri, "mimeType": mime, "text": text,
		}},
	})
}

func writeResourceJSON(id any, uri string, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		writeRPCError(id, -32603, "resource encode failed")
		return
	}
	writeResourceText(id, uri, "application/json", string(b))
}

func containsTraversal(s string) bool {
	return bytes.Contains([]byte(s), []byte("..")) || bytes.Contains([]byte(s), []byte("\\"))
}
