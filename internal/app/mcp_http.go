package app

import (
	"log"
	"sync"

	"github.com/Jwz-git/Daygo/internal/agentbridge"
	"github.com/Jwz-git/Daygo/internal/agentread"
	"github.com/Jwz-git/Daygo/internal/mcp"
)

// Only the writer starts the bridge. Its companion HTTP listener can be
// toggled independently, without disturbing CLI or stdio connections.
type sharedMCP struct {
	mu         sync.Mutex
	socketPath string
	port       int
	server     *mcp.HTTPServer
	reader     *agentread.Reader
}

func (b *Backend) startSharedMCP(socketPath string, port int) {
	if writable, _ := b.instanceOwnership(); !writable || socketPath == "" {
		return
	}
	h := &b.sharedMCP
	h.mu.Lock()
	h.socketPath, h.port = socketPath, port
	b.agentSocketActive.Store(true)
	h.mu.Unlock()
	b.refreshSharedMCP()
}

func (b *Backend) stopSharedMCP() {
	h := &b.sharedMCP
	h.mu.Lock()
	defer h.mu.Unlock()
	b.agentSocketActive.Store(false)
	h.socketPath = ""
	h.closeLocked()
}

func (h *sharedMCP) closeLocked() {
	if h.server != nil {
		h.server.Close()
		_ = h.reader.Close()
		h.server, h.reader = nil, nil
	}
}

func (b *Backend) refreshSharedMCP() {
	h := &b.sharedMCP
	h.mu.Lock()
	defer h.mu.Unlock()
	ctx := b.operationContext()
	if h.socketPath == "" || ctx.Err() != nil {
		return
	}
	// Re-read under the lock so concurrent setting writes cannot reapply an
	// older snapshot. A failed read closes the endpoint.
	snapshot, err := b.loadSettings(ctx)
	writable, _ := b.instanceOwnership()
	if err != nil || !writable || !snapshot.MCPHTTPEnabled {
		h.closeLocked()
		return
	}
	if h.server != nil && h.server.URL() != "" {
		return
	}
	h.closeLocked()
	reader, err := agentread.OpenAt(ctx, b.store().Path(), nil)
	if err != nil {
		log.Print("shared MCP reader unavailable")
		return
	}
	server, err := mcp.ListenHTTP(ctx, h.port, reader, agentbridge.NewClient(h.socketPath))
	if err != nil {
		_ = reader.Close()
		log.Print("shared MCP listener unavailable")
		return
	}
	h.server, h.reader = server, reader
}

func (h *sharedMCP) endpoint() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.server == nil {
		return ""
	}
	return h.server.URL()
}

// This method belongs to the private socket adapter, never to the Wails service.
func (a agentWriteHandler) MCPAuthorization(endpoint string) string {
	h := &a.backend.sharedMCP
	h.mu.Lock()
	defer h.mu.Unlock()
	if endpoint == "" || h.server == nil || h.server.URL() != endpoint {
		return ""
	}
	return h.server.Authorization()
}
