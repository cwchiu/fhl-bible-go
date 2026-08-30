package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
)

const (
	protocolVersion = "2024-11-05"
	serverName      = "fhl-bible-go"
	serverVersion   = "0.1"
)

// JSON-RPC 2.0 standard error codes.
const (
	codeParseError     = -32700
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
)

// rpcRequest is a JSON-RPC 2.0 request or notification.
type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// rpcResponse is a JSON-RPC 2.0 response.
type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Server is a minimal MCP stdio server that exposes FHL Bible tools.
type Server struct {
	tools  *toolSet
	logger *slog.Logger
}

// NewServer creates an MCP Server with the given dependencies and logger.
func NewServer(deps Dependencies, logger *slog.Logger) *Server {
	return &Server{
		tools:  newToolSet(deps),
		logger: logger,
	}
}

// Serve reads newline-delimited JSON-RPC messages from in and writes responses
// to out until in returns EOF or ctx is cancelled.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	// 1 MiB buffer for incoming messages.
	scanner.Buffer(make([]byte, 1<<20), 1<<20)

	enc := json.NewEncoder(out)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("read mcp input: %w", err)
			}
			return nil // EOF — client disconnected
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			s.logger.Debug("mcp parse error", "err", err)
			writeResponse(enc, rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage(`null`),
				Error:   &rpcError{Code: codeParseError, Message: err.Error()},
			})
			continue
		}

		// JSON-RPC notifications have no id — must not send a response.
		if len(req.ID) == 0 {
			s.logger.Debug("mcp notification", "method", req.Method)
			continue
		}

		s.logger.Debug("mcp request", "method", req.Method)
		resp := s.dispatch(ctx, &req)
		resp.JSONRPC = "2.0"
		resp.ID = req.ID
		writeResponse(enc, resp)
	}
}

func writeResponse(enc *json.Encoder, resp rpcResponse) {
	// Best-effort; if the writer is broken the next iteration will fail too.
	_ = enc.Encode(resp)
}

func (s *Server) dispatch(ctx context.Context, req *rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return s.handleInitialize()
	case "ping":
		return rpcResponse{Result: map[string]any{}}
	case "tools/list":
		return s.handleToolsList()
	case "tools/call":
		return s.handleToolsCall(ctx, req.Params)
	default:
		return rpcResponse{Error: &rpcError{
			Code:    codeMethodNotFound,
			Message: "method not found: " + req.Method,
		}}
	}
}

func (s *Server) handleInitialize() rpcResponse {
	return rpcResponse{
		Result: map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": serverName, "version": serverVersion},
		},
	}
}

func (s *Server) handleToolsList() rpcResponse {
	return rpcResponse{
		Result: map[string]any{"tools": s.tools.list()},
	}
}

type toolsCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func (s *Server) handleToolsCall(ctx context.Context, raw json.RawMessage) rpcResponse {
	var p toolsCallParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return rpcResponse{Error: &rpcError{Code: codeInvalidParams, Message: err.Error()}}
	}

	content, isError := s.tools.call(ctx, p.Name, p.Arguments)
	result := map[string]any{"content": content}
	if isError {
		result["isError"] = true
	}
	return rpcResponse{Result: result}
}
