package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

type framingMode int

const (
	frameNDJSON framingMode = iota
	frameContentLength
)

const (
	defaultProtocol = "2024-11-05"
	latestProtocol  = "2025-06-18"
)

var supportedProtocols = map[string]bool{
	defaultProtocol: true,
	"2025-03-26":    true,
	latestProtocol:  true,
}

func init() {
	if !supportedProtocols[defaultProtocol] || !supportedProtocols[latestProtocol] {
		panic("protocol offer disagrees with supportedProtocols")
	}
}

var (
	outMu   sync.Mutex
	outMode           = frameNDJSON
	outW    io.Writer = os.Stdout
)

var callCancelled atomic.Pointer[atomic.Bool]

type server struct {
	initialized bool
}

func runStdioServer(in io.Reader, out io.Writer) {
	outMu.Lock()
	outW = out
	outMode = frameNDJSON
	outMu.Unlock()
	var srv server
	r := bufio.NewReaderSize(in, 1024*1024)
	for {
		msg, mode, err := readMCPMessage(r)
		if errors.Is(err, errFrameTooLarge) {
			writeRPCError(nil, -32600, fmt.Sprintf("request exceeds %d MiB", maxFrameBytes>>20))
			continue
		}
		if err != nil {
			if err != io.EOF {
				fmt.Fprintf(os.Stderr, "stdin: %v\n", err)
				os.Exit(1)
			}
			return
		}
		if len(msg) == 0 {
			continue
		}
		outMu.Lock()
		outMode = mode
		outMu.Unlock()
		srv.dispatch(msg, mode)
	}
}

func (s *server) dispatch(msg []byte, mode framingMode) {
	var req map[string]any
	if err := json.Unmarshal(msg, &req); err != nil {
		fmt.Fprintf(os.Stderr, "parse error (%v): %s\n", mode, byteCount(msg))
		writeRPCError(nil, -32700, "parse error")
		return
	}
	method, _ := req["method"].(string)
	id := req["id"]
	if !s.initialized && method != "initialize" && method != "ping" {
		if id != nil {
			writeRPCError(id, -32002, "server not initialized; call initialize first")
		}
		return
	}
	switch method {
	case "initialize":
		s.initialized = true
		handleInitialize(id, req)
	case "tools/list":
		writeRPC(id, map[string]any{"tools": Tools.Advertised()})
	case "tools/call":
		DispatchToolCall(id, req)
	case "resources/list":
		writeRPC(id, map[string]any{"resources": advertisedResources()})
	case "resources/read":
		handleResourceRead(id, req)
	case "notifications/initialized", "initialized", "ping":
		if id != nil {
			writeRPC(id, map[string]any{})
		}
	default:
		if id != nil {
			writeRPCError(id, -32601, "method not found: "+method)
		}
	}
}

func negotiateProtocol(client string) string {
	if client == "" {
		return defaultProtocol
	}
	if supportedProtocols[client] {
		return client
	}
	return latestProtocol
}

func handleInitialize(id any, req map[string]any) {
	params, _ := req["params"].(map[string]any)
	clientProto, _ := params["protocolVersion"].(string)
	writeRPC(id, map[string]any{
		"protocolVersion": negotiateProtocol(clientProto),
		"capabilities": map[string]any{
			"tools":     map[string]any{},
			"resources": map[string]any{},
		},
		"serverInfo": map[string]any{
			"name":    "evident-output-mcp",
			"version": resolvedVersion(),
		},
		"instructions": serverInstructions,
	})
}

func byteCount(b []byte) string {
	return fmt.Sprintf("<%d bytes>", len(b))
}

func truncateForLog(b []byte, _ int) string {
	return byteCount(b)
}

func superviseTool(id any, name string, deadline time.Duration, fn func(*atomic.Bool)) {
	defer func() {
		if recovered := recover(); recovered != nil {
			fmt.Fprintf(os.Stderr, "tool panic: %v\n%s\n", recovered, debug.Stack())
			writeRPC(id, panicError(recovered))
		}
	}()
	if faultHook != nil {
		faultHook(name)
	}
	var cancelled atomic.Bool
	callCancelled.Store(&cancelled)
	defer callCancelled.Store(nil)
	timer := time.AfterFunc(deadline, func() { cancelled.Store(true) })
	defer timer.Stop()
	fn(&cancelled)
}

func writeRPC(id any, result any) {
	writeFramed(struct {
		JSONRPC string `json:"jsonrpc"`
		ID      any    `json:"id"`
		Result  any    `json:"result"`
	}{JSONRPC: "2.0", ID: id, Result: gateLateResult(result)})
}

func gateLateResult(result any) any {
	flag := callCancelled.Load()
	if flag == nil || !flag.Load() {
		return result
	}
	if resultMap, ok := result.(map[string]any); ok && resultMap["isError"] == true {
		return result
	}
	return toolError("deadline exceeded")
}

func writeRPCError(id any, code int, message string) {
	writeFramed(struct {
		JSONRPC string `json:"jsonrpc"`
		ID      any    `json:"id"`
		Error   any    `json:"error"`
	}{
		JSONRPC: "2.0",
		ID:      id,
		Error:   map[string]any{"code": code, "message": message},
	})
}

func writeFramed(v any) {
	outMu.Lock()
	defer outMu.Unlock()
	data, err := json.Marshal(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
		return
	}
	switch outMode {
	case frameContentLength:
		if _, err := fmt.Fprintf(outW, "Content-Length: %d\r\n\r\n%s", len(data), data); err != nil {
			fmt.Fprintf(os.Stderr, "write: %v\n", err)
		}
	default:
		if _, err := outW.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "write: %v\n", err)
			return
		}
		if _, err := outW.Write([]byte{'\n'}); err != nil {
			fmt.Fprintf(os.Stderr, "write: %v\n", err)
		}
	}
}
