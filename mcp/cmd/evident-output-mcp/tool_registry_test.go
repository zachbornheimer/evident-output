package main

import (
	"encoding/json"
	"strings"
	"testing"
)

var advertisedToolNames = []string{
	"evident_output_list_sections",
	"evident_output_get_documentation",
	"evident_output_adopt_plan",
	"evident_output_review",
	"evident_output_conformance",
	"evident_output_preview",
	"evident_output_explain",
	"evident_output_update",
}

var callableAliasNames = []string{
	"evident_output_list_guides",
	"evident_output_get_guidance",
}

func advertisedSet() map[string]bool {
	out := map[string]bool{}
	for _, tool := range Tools.Advertised() {
		name, _ := tool["name"].(string)
		out[name] = true
	}
	return out
}

// TestToolRegistryMatchesToolList splits advertised (tools/list) from
// callable (tools/call). Advertised tools resolve to a visible handler.
// Aliases stay callable and hidden.
func TestToolRegistryMatchesToolList(t *testing.T) {
	advertised := advertisedSet()
	for name := range advertised {
		tool, ok := Tools.Resolve(name)
		if !ok || tool.Hidden || tool.Call == nil {
			t.Errorf("tool %q is advertised but does not resolve to a visible handler", name)
		}
		if _, ok := tool.inputSchema()["properties"].(map[string]any); !ok {
			t.Errorf("tool %q is advertised without an input schema", name)
		}
	}
	for _, name := range callableAliasNames {
		tool, ok := Tools.Resolve(name)
		if !ok || !tool.Hidden || tool.Call == nil {
			t.Errorf("alias %q must remain callable and hidden", name)
		}
		if advertised[name] {
			t.Errorf("alias %q must not appear in tools/list", name)
		}
	}
	for _, tool := range Tools.tools {
		if advertised[tool.Name] || tool.Hidden {
			continue
		}
		t.Errorf("tool %q is neither advertised nor hidden", tool.Name)
	}
}

// TestNewMCPToolsAdvertised pins tools/list to exactly the advertised names.
func TestNewMCPToolsAdvertised(t *testing.T) {
	advertised := advertisedSet()
	if len(advertised) != len(advertisedToolNames) {
		t.Errorf("advertised %d tools, want %d: %v", len(advertised), len(advertisedToolNames), advertised)
	}
	for _, name := range advertisedToolNames {
		if !advertised[name] {
			t.Errorf("expected tool %q in tools/list", name)
		}
	}
	for _, name := range callableAliasNames {
		if advertised[name] {
			t.Errorf("alias %q must not be advertised", name)
		}
	}
}

func TestMCP_ToolsListIncludesUpdateWithSchema(t *testing.T) {
	bin := buildMCP(t)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
	}, "\n") + "\n"
	out := runMCP(t, bin, in)
	var update map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(out), "\n") {
		var msg map[string]any
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}
		result, _ := msg["result"].(map[string]any)
		tools, _ := result["tools"].([]any)
		for _, raw := range tools {
			tm, _ := raw.(map[string]any)
			if tm["name"] == "evident_output_update" {
				update = tm
			}
		}
	}
	if update == nil {
		t.Fatalf("tools/list missing evident_output_update: %s", out)
	}
	schema, _ := update["inputSchema"].(map[string]any)
	if len(schema) == 0 {
		t.Fatalf("evident_output_update missing inputSchema: %v", update)
	}
	if schema["type"] != "object" {
		t.Fatalf("inputSchema.type=%v", schema["type"])
	}
	props, _ := schema["properties"].(map[string]any)
	if _, ok := props["version"]; !ok {
		t.Fatalf("inputSchema missing version: %v", schema)
	}
	if _, ok := props["directory"]; !ok {
		t.Fatalf("inputSchema missing directory: %v", schema)
	}
	listed := listedToolNames(t, out)
	if len(listed) != len(advertisedToolNames) {
		t.Fatalf("advertised %d tools, want %d: %v", len(listed), len(advertisedToolNames), listed)
	}
}
