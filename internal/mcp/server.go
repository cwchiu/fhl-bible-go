package mcp

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"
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
	s.logger.Info("mcp stdio server ready",
		"transport", "stdio",
		"protocol", protocolVersion,
		"note", "send JSON-RPC 2.0 on stdin; responses on stdout")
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

	s.logger.Info("mcp tools/call", "tool", p.Name)
	content, isError := s.tools.call(ctx, p.Name, p.Arguments)
	if isError {
		s.logger.Info("mcp tools/call error", "tool", p.Name, "text", content[0].Text)
	}
	result := map[string]any{"content": content}
	if isError {
		result["isError"] = true
	}
	return rpcResponse{Result: result}
}

// ---------------------------------------------------------------------------
// HTTP+SSE transport
// ---------------------------------------------------------------------------

// session represents an active SSE client connection.
type session struct {
	id   string
	ch   chan []byte
	done chan struct{}
}

// sessionMap manages active SSE sessions thread-safely.
type sessionMap struct {
	mu       sync.Mutex
	sessions map[string]*session
}

func (sm *sessionMap) create() *session {
	var b [16]byte
	_, _ = rand.Read(b[:])
	id := fmt.Sprintf("%x", b)
	sess := &session{
		id:   id,
		ch:   make(chan []byte, 32),
		done: make(chan struct{}),
	}
	sm.mu.Lock()
	if sm.sessions == nil {
		sm.sessions = make(map[string]*session)
	}
	sm.sessions[id] = sess
	sm.mu.Unlock()
	return sess
}

func (sm *sessionMap) get(id string) *session {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.sessions[id]
}

func (sm *sessionMap) remove(sess *session) {
	sm.mu.Lock()
	delete(sm.sessions, sess.id)
	sm.mu.Unlock()
	close(sess.done)
}

// ServeHTTP starts an HTTP+SSE MCP server listening on addr (host:port).
// Clients connect via GET /sse to receive SSE events and POST to
// /message?sessionId=<id> to send JSON-RPC requests.
func (s *Server) ServeHTTP(ctx context.Context, addr string) error {
	// Bind the socket first so we know the actual address before logging.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("mcp http listen %s: %w", addr, err)
	}

	actualAddr := ln.Addr().String()
	s.logger.Info("mcp http server ready",
		"addr", actualAddr,
		"sse_url", "http://"+actualAddr+"/sse",
		"message_url", "http://"+actualAddr+"/message?sessionId=<id>",
		"transport", "http+sse",
		"protocol", protocolVersion,
	)

	srv := &http.Server{
		Handler:     s.NewHTTPHandler(ctx),
		ReadTimeout: 30 * time.Second,
		// WriteTimeout intentionally 0: SSE connections are long-lived.
		IdleTimeout: 60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("mcp http server: %w", err)
	}
	return nil
}

// NewHTTPHandler returns an http.Handler for the HTTP+SSE MCP transport.
// Use this for embedding in existing servers or for testing with httptest.
func (s *Server) NewHTTPHandler(ctx context.Context) http.Handler {
	sessions := &sessionMap{}
	mux := http.NewServeMux()
	mux.HandleFunc("/sse", s.handleSSE(ctx, sessions))
	mux.HandleFunc("/message", s.handleMessage(ctx, sessions))
	return mux
}

func (s *Server) handleSSE(ctx context.Context, sessions *sessionMap) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		sess := sessions.create()
		s.logger.Info("mcp sse connected", "session", sess.id, "remote", r.RemoteAddr)
		defer func() {
			sessions.remove(sess)
			s.logger.Info("mcp sse disconnected", "session", sess.id)
		}()

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// Tell the client which URL to POST requests to.
		fmt.Fprintf(w, "event: endpoint\ndata: /message?sessionId=%s\n\n", sess.id)
		flusher.Flush()

		for {
			select {
			case msg := <-sess.ch:
				fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
				flusher.Flush()
			case <-sess.done:
				return
			case <-r.Context().Done():
				return
			case <-ctx.Done():
				return
			}
		}
	}
}

func (s *Server) handleMessage(ctx context.Context, sessions *sessionMap) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		sessionID := r.URL.Query().Get("sessionId")
		sess := sessions.get(sessionID)
		if sess == nil {
			s.logger.Info("mcp unknown session", "session", sessionID)
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}

		var req rpcRequest
		if err := json.Unmarshal(body, &req); err != nil {
			s.logger.Debug("mcp http parse error", "err", err, "session", sessionID)
			resp := rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage(`null`),
				Error:   &rpcError{Code: codeParseError, Message: err.Error()},
			}
			data, _ := json.Marshal(resp)
			sendToSession(sess, data, ctx)
			w.WriteHeader(http.StatusAccepted)
			return
		}

		// Notifications (no id) must not produce a response.
		if len(req.ID) == 0 {
			s.logger.Debug("mcp http notification", "method", req.Method, "session", sessionID)
			w.WriteHeader(http.StatusAccepted)
			return
		}

		s.logger.Debug("mcp http request", "method", req.Method, "session", sessionID)

		// Dispatch asynchronously so the POST returns immediately.
		go func() {
			resp := s.dispatch(ctx, &req)
			resp.JSONRPC = "2.0"
			resp.ID = req.ID
			data, err := json.Marshal(resp)
			if err != nil {
				s.logger.Error("mcp marshal response", "err", err)
				return
			}
			sendToSession(sess, data, ctx)
		}()

		w.WriteHeader(http.StatusAccepted)
	}
}

func sendToSession(sess *session, data []byte, ctx context.Context) {
	select {
	case sess.ch <- data:
	case <-sess.done:
	case <-ctx.Done():
	}
}
