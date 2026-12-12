package main

import "sync/atomic"

const deadlineArg = "deadline_ms"

type Field struct {
	Name  string
	Type  string
	Items string
}

type ToolFunc func(id any, args map[string]any, cancelled *atomic.Bool)

type Tool struct {
	Name        string
	Description string
	Fields      []Field
	Required    []string
	Call        ToolFunc
	Hidden      bool
}

type Catalog struct {
	tools  []Tool
	byName map[string]Tool
}

func mustCatalog(tools []Tool) Catalog {
	c := Catalog{tools: tools, byName: make(map[string]Tool, len(tools))}
	for _, tool := range tools {
		if !validToolName(tool.Name) {
			panic("invalid tool name: " + tool.Name)
		}
		if _, dup := c.byName[tool.Name]; dup {
			panic("duplicate tool name: " + tool.Name)
		}
		if tool.Call == nil {
			panic("tool has no handler: " + tool.Name)
		}
		c.byName[tool.Name] = tool
	}
	return c
}

func (c Catalog) Advertised() []map[string]any {
	out := make([]map[string]any, 0, len(c.tools))
	for _, tool := range c.tools {
		if tool.Hidden {
			continue
		}
		out = append(out, map[string]any{
			"name":        tool.Name,
			"description": tool.Description,
			"inputSchema": tool.inputSchema(),
		})
	}
	return out
}

func (c Catalog) Resolve(name string) (Tool, bool) {
	tool, ok := c.byName[name]
	return tool, ok
}

func (t Tool) inputSchema() map[string]any {
	props := map[string]any{
		deadlineArg: map[string]any{"type": "integer"},
	}
	for _, field := range t.Fields {
		spec := map[string]any{"type": field.Type}
		if field.Items != "" {
			spec["items"] = map[string]any{"type": field.Items}
		}
		props[field.Name] = spec
	}
	schema := map[string]any{"type": "object", "properties": props}
	if len(t.Required) > 0 {
		schema["required"] = t.Required
	}
	return schema
}

func (t Tool) allows(key string) bool {
	if key == deadlineArg {
		return true
	}
	for _, field := range t.Fields {
		if field.Name == key {
			return true
		}
	}
	return false
}

func validToolName(name string) bool {
	return len(name) > 0 && len(name) <= toolNameMaxLen && toolNameRE.MatchString(name)
}

func str(name string) Field { return Field{Name: name, Type: "string"} }

func integer(name string) Field { return Field{Name: name, Type: "integer"} }

func strArray(name string) Field {
	return Field{Name: name, Type: "array", Items: "string"}
}

func objectField(name string) Field { return Field{Name: name, Type: "object"} }

var Tools = mustCatalog([]Tool{
	{
		Name:        "evident_output_list_sections",
		Description: "List the full docs corpus servable via evident_output_get_documentation (reference, development, MCP wiring, adoption ladder, per-concept guides)",
		Fields:      []Field{str("query")},
		Call:        handleListSections,
	},
	{
		Name:        "evident_output_get_documentation",
		Description: "Retrieve one or more documentation sections by id (see evident_output_list_sections)",
		Fields:      []Field{strArray("ids")},
		Call:        handleGetDocumentation,
	},
	{
		Name:        "evident_output_adopt_plan",
		Description: "Inventory non-evo CLI output (fmt.Print*/log.*/os.Stdout/spinner libs) under a directory and return a paged migration plan keyed to the adoption ladder",
		Fields:      []Field{str("directory"), str("cursor"), integer("limit")},
		Required:    []string{"directory"},
		Call:        handleAdoptPlan,
	},
	{
		Name:        "evident_output_review",
		Description: "Review Go source, a local directory, multi-file package, transcript, or structured JSON for evo misuse. MUST be used when migrating existing evo call sites (the autofixer, same role as svelte-autofixer): pass Go source or kind=directory, apply every suggestion, call again until zero findings",
		Fields:      []Field{str("source"), str("file"), str("directory"), str("kind"), objectField("files"), str("desired_version")},
		Call:        handleReview,
	},
	{
		Name:        "evident_output_conformance",
		Description: "Answer whether a repo's Evo usage is current: what is stale, unsafe, mechanically upgradable, has explicit vs opaque provenance, or needs developer intent. Same inputs as evident_output_review (source/file or kind=directory); returns {target_version, findings[{rule,severity,file,line,summary,migration}]}",
		Fields:      []Field{str("source"), str("file"), str("directory"), str("kind"), str("desired_version"), str("target_version")},
		Call:        handleConformanceTool,
	},
	{
		Name:        "evident_output_update",
		Description: "Install a matching evident-output-mcp binary for a go.mod pin (--directory) or a release tag (--version), then symlink into ~/.local/bin. Requires version XOR directory. After it returns, restart the MCP host.",
		Fields:      []Field{str("version"), str("directory")},
		Call:        callUpdate,
	},
	{
		Name:        "evident_output_preview",
		Description: "Preview plain profiles for a declarative scene",
		Fields:      []Field{str("subject"), str("item"), str("state"), str("debug")},
		Call:        handlePreview,
	},
	{
		Name:        "evident_output_explain",
		Description: "Explain a stable rule ID",
		Fields:      []Field{str("rule_id")},
		Call:        callExplain,
	},
	{
		Name:   "evident_output_list_guides",
		Fields: []Field{str("use_case"), integer("max_tokens")},
		Call:   callListGuides,
		Hidden: true,
	},
	{
		Name:   "evident_output_get_guidance",
		Fields: []Field{strArray("ids"), integer("max_tokens")},
		Call:   callGetGuidance,
		Hidden: true,
	},
})
