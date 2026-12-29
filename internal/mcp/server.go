package mcp

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cwchiu/fhl-bible-go/internal/buildinfo"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	protocolVersion           = "2024-11-05" // HTTP+SSE (sse transport)
	streamableProtocolVersion = "2025-03-26" // Streamable HTTP (http transport)
	serverName                = "fhl-bible-go"

	// Transport bounds (issue #55): cap concurrent SSE sessions and
	// in-flight tool dispatches so one client cannot exhaust the
	// process or the upstream API.
	maxSSESessions        = 64
	maxConcurrentDispatch = 32
	maxRequestBodyBytes   = 1 << 20
)

// sessionLogID returns a short hash of a session ID for logs; the raw
// ID is a bearer-like capability for /message and must not be logged.
func sessionLogID(id string) string {
	sum := sha256.Sum256([]byte(id))
	return fmt.Sprintf("%x", sum[:4])
}

// originAllowed implements the MCP DNS-rebinding defense: requests
// without an Origin header (non-browser clients) pass; browser
// requests must come from a loopback origin.
func originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := u.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// checkOrigin rejects disallowed browser origins and echoes an
// allowed Origin instead of a wildcard CORS header.
func checkOrigin(w http.ResponseWriter, r *http.Request) bool {
	if !originAllowed(r) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	}
	return true
}

// readBody reads a request body with a hard size cap (413 over cap,
// instead of silently truncating at the limit).
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes+1))
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return nil, false
	}
	if len(body) > maxRequestBodyBytes {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return nil, false
	}
	return body, true
}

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
	sem    chan struct{} // bounds concurrent HTTP dispatches
}

// NewServer creates an MCP Server with the given dependencies and logger.
func NewServer(deps Dependencies, logger *slog.Logger) *Server {
	return &Server{
		tools:  newToolSet(deps),
		logger: logger,
		sem:    make(chan struct{}, maxConcurrentDispatch),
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

// dispatchBounded runs dispatch under the concurrency semaphore;
// it returns ok=false when saturated so HTTP handlers can answer 429
// instead of queueing unbounded work.
func (s *Server) dispatchBounded(ctx context.Context, req *rpcRequest) (rpcResponse, bool) {
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
		return s.dispatch(ctx, req), true
	default:
		return rpcResponse{}, false
	}
}

func (s *Server) handleInitialize() rpcResponse {
	return rpcResponse{
		Result: map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": serverName, "version": buildinfo.MCPVersion()},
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
// Streamable HTTP transport (MCP 2025-03-26, stateless)
// ---------------------------------------------------------------------------

// ServeStreamableHTTP starts a stateless MCP Streamable HTTP server (protocol 2025-03-26).
// Single endpoint POST /mcp: client sends JSON-RPC, server responds with JSON inline.
// Optional GET /mcp for server-initiated SSE notifications (kept open until ctx cancel).
func (s *Server) ServeStreamableHTTP(ctx context.Context, addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("mcp http listen %s: %w", addr, err)
	}

	actualAddr := ln.Addr().String()
	s.logger.Info("mcp streamable http server ready",
		"addr", actualAddr,
		"endpoint", "http://"+actualAddr+"/mcp",
		"transport", "streamable-http",
		"protocol", streamableProtocolVersion,
	)

	srv := &http.Server{
		Handler:     s.NewStreamableHTTPHandler(ctx),
		ReadTimeout: 30 * time.Second,
		IdleTimeout: 60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("mcp streamable http server: %w", err)
	}
	return nil
}

// NewStreamableHTTPHandler returns an http.Handler for the Streamable HTTP transport.
// Suitable for testing with httptest or embedding in existing HTTP servers.
func (s *Server) NewStreamableHTTPHandler(ctx context.Context) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", s.handleStreamable(ctx))
	return mux
}

func (s *Server) handleStreamable(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !checkOrigin(w, r) {
			return
		}
		switch r.Method {
		case http.MethodPost:
			s.handleStreamablePost(ctx, w, r)
		case http.MethodGet:
			// Optional: server-initiated SSE stream for notifications.
			// We keep the connection open but send no messages (no server push in this impl).
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.WriteHeader(http.StatusOK)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			select {
			case <-r.Context().Done():
			case <-ctx.Done():
			}
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (s *Server) handleStreamablePost(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	body, ok := readBody(w, r)
	if !ok {
		return
	}

	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		s.logger.Debug("mcp streamable parse error", "err", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(rpcResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`null`),
			Error:   &rpcError{Code: codeParseError, Message: err.Error()},
		})
		return
	}

	// Notification (no id): acknowledge with 202, no response body.
	if len(req.ID) == 0 {
		s.logger.Debug("mcp streamable notification", "method", req.Method)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	s.logger.Debug("mcp streamable request", "method", req.Method)

	var resp rpcResponse
	if req.Method == "initialize" {
		// Streamable HTTP uses protocol version 2025-03-26.
		resp = rpcResponse{
			Result: map[string]any{
				"protocolVersion": streamableProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": serverName, "version": buildinfo.MCPVersion()},
			},
		}
	} else {
		// Cancel upstream work when the client disconnects or the
		// server shuts down, whichever comes first.
		dctx, cancel := context.WithCancel(ctx)
		stop := context.AfterFunc(r.Context(), cancel)
		var ok bool
		resp, ok = s.dispatchBounded(dctx, &req)
		stop()
		cancel()
		if !ok {
			http.Error(w, "too many concurrent requests", http.StatusTooManyRequests)
			return
		}
	}
	resp.JSONRPC = "2.0"
	resp.ID = req.ID

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		s.logger.Error("mcp streamable encode response", "err", err)
	}
}

// ---------------------------------------------------------------------------
// HTTP+SSE transport (MCP 2024-11-05, legacy — use sse transport)
// ---------------------------------------------------------------------------

// session represents an active SSE client connection.
type session struct {
	id     string
	ch     chan []byte
	done   chan struct{}
	ctx    context.Context // cancelled when the session ends
	cancel context.CancelFunc
}

// sessionMap manages active SSE sessions thread-safely.
type sessionMap struct {
	mu       sync.Mutex
	sessions map[string]*session
}

// create registers a new session, or returns ok=false when the
// session cap is reached.
func (sm *sessionMap) create() (sess *session, ok bool) {
	var b [16]byte
	_, _ = rand.Read(b[:])
	id := fmt.Sprintf("%x", b)
	sess = &session{
		id:   id,
		ch:   make(chan []byte, 32),
		done: make(chan struct{}),
	}
	sess.ctx, sess.cancel = context.WithCancel(context.Background())
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.sessions == nil {
		sm.sessions = make(map[string]*session)
	}
	if len(sm.sessions) >= maxSSESessions {
		return nil, false
	}
	sm.sessions[id] = sess
	return sess, true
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
	sess.cancel()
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
		if !checkOrigin(w, r) {
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		sess, ok := sessions.create()
		if !ok {
			http.Error(w, "too many sessions", http.StatusServiceUnavailable)
			return
		}
		s.logger.Info("mcp sse connected", "session", sessionLogID(sess.id), "remote", r.RemoteAddr)
		defer func() {
			sessions.remove(sess)
			s.logger.Info("mcp sse disconnected", "session", sessionLogID(sess.id))
		}()

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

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
		if !checkOrigin(w, r) {
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		sessionID := r.URL.Query().Get("sessionId")
		sess := sessions.get(sessionID)
		if sess == nil {
			s.logger.Info("mcp unknown session", "session", sessionLogID(sessionID))
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}

		body, ok := readBody(w, r)
		if !ok {
			return
		}

		var req rpcRequest
		if err := json.Unmarshal(body, &req); err != nil {
			s.logger.Debug("mcp http parse error", "err", err, "session", sessionLogID(sessionID))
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
			s.logger.Debug("mcp http notification", "method", req.Method, "session", sessionLogID(sessionID))
			w.WriteHeader(http.StatusAccepted)
			return
		}

		s.logger.Debug("mcp http request", "method", req.Method, "session", sessionLogID(sessionID))

		// Dispatch asynchronously so the POST returns immediately.
		// The dispatch is cancelled when the SSE client disconnects
		// (sess.done) or the server shuts down, and bounded by the
		// concurrency semaphore.
		go func() {
			dctx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(sess.ctx, cancel)
			defer stop()
			defer cancel()
			resp, ok := s.dispatchBounded(dctx, &req)
			if !ok {
				resp = rpcResponse{Error: &rpcError{Code: codeInvalidParams, Message: "too many concurrent requests; retry later"}}
			}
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
