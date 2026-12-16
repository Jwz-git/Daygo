package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jwz-git/Daygo/internal/agentbridge"
	"github.com/Jwz-git/Daygo/internal/mcp"
)

func TestSharedMCPHost(t *testing.T) {
	dir, err := os.MkdirTemp("", "dgm")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "agent.sock")
	t.Setenv("DAYGO_DB", filepath.Join(dir, "unused.sqlite"))
	b, events := writerBackendWithStore(t, dir)
	var audit bytes.Buffer
	bridge := agentbridge.NewServer(agentWriteHandler{backend: b}, &audit)
	if err := bridge.Start(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bridge.Close() })
	b.startSharedMCP(path, 0)
	t.Cleanup(b.stopSharedMCP)
	endpoint := func() string {
		dto, err := b.GetAgentConnection()
		if err != nil {
			t.Fatal(err)
		}
		return dto.MCPHTTPURL
	}
	headers := func(url string) string {
		var buf bytes.Buffer
		t.Setenv("CLAUDE_CODE_MCP_SERVER_URL", url)
		if err := mcp.WriteHTTPHeaders(t.Context(), &buf); err != nil {
			return ""
		}
		var obj map[string]string
		if err := json.Unmarshal(buf.Bytes(), &obj); err != nil || len(obj) != 1 {
			t.Fatal("bad header shape")
		}
		return obj["Authorization"]
	}
	enable := func(v bool) {
		snapshot, err := b.UpdateSettings(SettingsPatchDTO{MCPHTTPEnabled: &v})
		if err != nil || snapshot.System.MCPHTTPEnabled != v {
			t.Fatalf("toggle failed: %v", err)
		}
	}
	if endpoint() != "" || headers("http://127.0.0.1:47831/mcp") != "" {
		t.Fatal("HTTP should be opt-in")
	}
	enable(true)
	url := endpoint()
	auth := headers(url)
	if url == "" || auth == "" || headers("") != "" || headers(url+"/other") != "" || headers("https://example.org/mcp") != "" {
		t.Fatal("headers must match the running endpoint")
	}
	dto, _ := b.GetAgentConnection()
	raw, _ := json.Marshal(dto)
	if bytes.Contains(raw, []byte(auth)) || audit.Len() != 0 {
		t.Fatal("credential leaked or handshake audited as write")
	}
	call := func(token, tool string, want int) string {
		req, err := http.NewRequestWithContext(t.Context(), "POST", endpoint(), strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":`+tool+`}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Authorization", token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatalf("status=%d, read=%v", resp.StatusCode, err)
		}
		return string(data)
	}
	read := `{"name":"timeline","arguments":{"day":"2026-09-12"}}`
	if !strings.Contains(call(auth, read, 200), "schema_version") {
		t.Fatal("fixture read failed")
	}
	write := `{"name":"goal_set","arguments":{"day":"2026-09-12","focusTargetMinutes":120}}`
	if !strings.Contains(call(auth, write, 200), "edits_disabled") {
		t.Fatal("write should be gated")
	}
	on := true
	if _, err := b.UpdateSettings(SettingsPatchDTO{AgentEditsEnabled: &on}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(call(auth, write, 200), "isError") || events.count(EventGoalUpdated) != 1 {
		t.Fatal("missing write event")
	}
	on = false
	if _, err := b.UpdateSettings(SettingsPatchDTO{AgentEditsEnabled: &on}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call(auth, write, 200), "edits_disabled") {
		t.Fatal("gate not rechecked")
	}
	// A host restart reads back the opt-in, reopens only one listener and rotates auth.
	b.stopSharedMCP()
	if endpoint() != "" || headers(url) != "" {
		t.Fatal("still active after stop")
	}
	b.startSharedMCP(path, 0)
	fresh := headers(endpoint())
	if fresh == "" || fresh == auth {
		t.Fatal("credential not rotated")
	}
	call(auth, read, 401)
	enable(false)
	if endpoint() != "" || headers(url) != "" {
		t.Fatal("disabled HTTP still active")
	}
	b.stopSharedMCP()
	if err := bridge.Close(); err != nil {
		t.Fatal(err)
	}
	if strings.Count(audit.String(), `"source":"mcp"`) != 1 || strings.Contains(audit.String(), auth) || strings.Contains(audit.String(), "focusTargetMinutes") {
		t.Fatal("bad audit")
	}
}

func TestSharedMCPPortInUse(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	b, _ := writerBackendWithStore(t, t.TempDir())
	enabled := true
	if _, err := b.UpdateSettings(SettingsPatchDTO{MCPHTTPEnabled: &enabled}); err != nil {
		t.Fatal(err)
	}
	b.startSharedMCP("unused", ln.Addr().(*net.TCPAddr).Port)
	defer b.stopSharedMCP()
	dto, _ := b.GetAgentConnection()
	if dto.MCPHTTPURL != "" {
		t.Fatal("unexpected fallback listener")
	}
}

func TestSharedMCPReadOnlyInstance(t *testing.T) {
	dir := t.TempDir()
	writer, _ := writerBackendWithStore(t, dir)
	enabled := true
	if _, err := writer.UpdateSettings(SettingsPatchDTO{MCPHTTPEnabled: &enabled}); err != nil {
		t.Fatal(err)
	}
	reader := newBackend(fixedClock{}, nil, openTestStore(t, dir, false), true, true)
	reader.startSharedMCP("unused", 0)
	defer reader.stopSharedMCP()
	dto, _ := reader.GetAgentConnection()
	if dto.SocketActive || dto.MCPHTTPURL != "" {
		t.Fatal("read-only instance advertised an agent endpoint")
	}
}
