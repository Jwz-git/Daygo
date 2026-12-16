package agentbridge

import (
	"context"
	"encoding/json"
	"strings"
)

// mcpHeaders is a private handshake on the same 0600 socket, outside Operations.
// It never enters the write executor or the audit log, even with edits enabled.
const mcpHeaders = "mcp_headers"

type mcpHeaderProvider interface {
	MCPAuthorization(endpoint string) string
}

type mcpHeaderSet struct {
	Authorization string `json:"Authorization"`
}

func (s *Server) headers(req Request) Response {
	h, ok := s.handler.(mcpHeaderProvider)
	var url string
	if !ok || req.Source != SourceMCP || json.Unmarshal(req.Arguments, &url) != nil || url == "" {
		return failure(CodeInvalidArgument, "invalid MCP handshake")
	}
	auth := h.MCPAuthorization(url)
	if auth == "" {
		return failure(CodeNotFound, "shared MCP unavailable")
	}
	data, _ := json.Marshal(mcpHeaderSet{Authorization: auth})
	return Response{OK: true, Data: data}
}

// MCPHeaders is used only by the short-lived client header helper.
func (c *Client) MCPHeaders(ctx context.Context, endpoint string) (json.RawMessage, error) {
	data, err := c.Do(ctx, mcpHeaders, endpoint, SourceMCP)
	if err != nil {
		return nil, err
	}
	// Never let a malformed socket response supply arbitrary client headers.
	var headers mcpHeaderSet
	if json.Unmarshal(data, &headers) != nil || !strings.HasPrefix(headers.Authorization, "Bearer ") || strings.ContainsAny(headers.Authorization, "\r\n") {
		return nil, Errorf(CodeProtocolError, "invalid MCP header response")
	}
	return json.Marshal(headers)
}
