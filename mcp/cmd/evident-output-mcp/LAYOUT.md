tools_registry.go: one catalog of MCP tools; advertised projection and name lookup
tool_dispatch.go: untrusted tools/call boundary; resolve, reject unknown fields, supervise
tool_reply.go: MCP tool result value; fact or error, encoded, never sent
main.go: stdio session; writes RPC and refuses a late result
