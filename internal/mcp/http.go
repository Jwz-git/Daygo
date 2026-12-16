package mcp

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"
)

// A stable loopback endpoint keeps the copied config valid across launches.
// If occupied, fail closed instead of telling clients to use a different port.
const HTTPPort = 47831
const maxHTTPBytes = 1 << 20

// HTTPServer owns one stateless endpoint. A shared reader and a one-shot
// socket client are safe for concurrent dispatch. No sessions are retained.
type HTTPServer struct {
	server *http.Server
	rpcMu  sync.RWMutex
	rpc    *Server
	auth   string
	slots  chan struct{}
	cancel context.CancelFunc
	done   chan struct{}
}

func ListenHTTP(parent context.Context, port int, reader Reader, writer Writer) (*HTTPServer, error) {
	var lc net.ListenConfig
	listener, err := lc.Listen(parent, "tcp4", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	s := &HTTPServer{
		rpc:    &Server{reader: reader, writer: writer},
		auth:   "Bearer " + rand.Text(),
		slots:  make(chan struct{}, 16),
		cancel: cancel,
		done:   make(chan struct{}),
	}
	s.server = &http.Server{
		Addr:              listener.Addr().String(),
		Handler:           s,
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      16 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	go func() {
		defer close(s.done)
		defer cancel()
		stop := context.AfterFunc(ctx, func() { _ = s.server.Close() })
		defer stop()
		if err := s.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Print("local MCP listener stopped unexpectedly")
		}
	}()
	return s, nil
}

func (s *HTTPServer) URL() string {
	select {
	case <-s.done:
		return ""
	default:
		return "http://" + s.server.Addr + "/mcp"
	}
}

// Authorization is for the private socket handshake only, never a binding.
func (s *HTTPServer) Authorization() string { return s.auth }

func (s *HTTPServer) Close() {
	s.cancel()
	_ = s.server.Close()
	<-s.done
	// http.Server.Close closes connections but does not join handlers. Drain
	// dispatches before the host closes the underlying read-only store.
	s.rpcMu.Lock()
	s.rpc = nil
	s.rpcMu.Unlock()
}

func supportedVersion(v string) bool {
	switch v {
	case "2025-03-26", "2025-06-18", "2025-11-25":
		return true
	}
	return false
}

func (s *HTTPServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// No web clients or cross-origin access, including Origin: null.
	if r.Host != s.server.Addr || len(r.Header.Values("Origin")) != 0 {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if r.RequestURI != "/mcp" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(s.auth)) != 1 {
		w.Header().Set("WWW-Authenticate", `Bearer realm="Daygo"`)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if versions := r.Header.Values("MCP-Protocol-Version"); len(versions) > 1 || (len(versions) == 1 && !supportedVersion(versions[0])) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxHTTPBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
		return
	}
	var req rpcRequest
	if !utf8.Valid(body) || json.Unmarshal(body, &req) != nil || req.JSONRPC != jsonRPCVersion || req.Method == "" || !validHTTPID(req.ID) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.isNotification() {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	s.rpcMu.RLock()
	defer s.rpcMu.RUnlock()
	if s.rpc == nil || r.Context().Err() != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	resp := s.rpc.dispatch(ctx, req)
	if result, ok := resp.Result.(initResult); ok && !supportedVersion(result.ProtocolVersion) {
		result.ProtocolVersion = "2025-11-25"
		resp.Result = result
	}
	data, err := json.Marshal(resp)
	if err != nil || len(data) > maxHTTPBytes {
		id := req.ID
		if len(id) > maxHTTPBytes-256 {
			id = nil
		}
		data, _ = json.Marshal(errorResponse(id, codeInternalError, "response too large"))
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

// MCP request IDs are strings or integers. An omitted ID is a notification.
func validHTTPID(id json.RawMessage) bool {
	if len(id) == 0 || id[0] == '"' {
		return true
	}
	_, err := strconv.ParseInt(string(id), 10, 64)
	return err == nil
}
