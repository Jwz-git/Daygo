package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/agentread"
)

func testHTTP(t *testing.T, reader Reader, writer Writer) *HTTPServer {
	t.Helper()
	s, err := ListenHTTP(t.Context(), 0, reader, writer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func postMCP(t *testing.T, s *HTTPServer, body string, change func(*http.Request), want int) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, s.URL(), strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", s.Authorization())
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if change != nil {
		change(req)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != want {
		t.Fatalf("status=%d want=%d read=%v", resp.StatusCode, want, err)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "" || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("unsafe response headers")
	}
	return string(data)
}

func TestHTTPTransport(t *testing.T) {
	s := testHTTP(t, fakeReader{}, &fakeWriter{})
	if !strings.HasPrefix(s.URL(), "http://127.0.0.1:") || !strings.HasSuffix(s.URL(), "/mcp") || !strings.HasPrefix(s.Authorization(), "Bearer ") {
		t.Fatal("expected authenticated loopback endpoint")
	}
	init := postMCP(t, s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`, nil, 200)
	if !strings.Contains(init, `"protocolVersion":"2025-11-25"`) {
		t.Fatal("bad handshake")
	}
	if postMCP(t, s, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, nil, 202) != "" {
		t.Fatal("notification has body")
	}
	list := postMCP(t, s, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, func(r *http.Request) { r.Header.Set("Mcp-Protocol-Version", "2025-11-25") }, 200)
	var resp struct {
		Result toolsListResult `json:"result"`
	}
	if json.Unmarshal([]byte(list), &resp) != nil || len(resp.Result.Tools) != len(catalog) {
		t.Fatal("catalog mismatch")
	}
	for _, day := range []string{"2026-01-01", "2026-01-02", "2026-01-03", "2026-01-04"} {
		t.Run(day, func(t *testing.T) {
			t.Parallel()
			reply := postMCP(t, s, `{"jsonrpc":"2.0","id":"same","method":"tools/call","params":{"name":"timeline","arguments":{"day":"`+day+`"}}}`, nil, 200)
			if !strings.Contains(reply, day) || !strings.Contains(reply, `"id":"same"`) {
				t.Fatal("mixed HTTP replies")
			}
		})
	}
}

func TestHTTPRejectsBeforeDispatch(t *testing.T) {
	w := &fakeWriter{}
	s := testHTTP(t, fakeReader{}, w)
	write := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"goal_set","arguments":{}}}`
	for _, tc := range []struct {
		name   string
		change func(*http.Request)
		status int
	}{
		{"no credentials", func(r *http.Request) { r.Header.Del("Authorization") }, 401},
		{"wrong credentials", func(r *http.Request) { r.Header.Set("Authorization", "Bearer invalid") }, 401},
		{"duplicate credentials", func(r *http.Request) { r.Header.Add("Authorization", "Bearer invalid") }, 401},
		{"origin", func(r *http.Request) { r.Header.Set("Origin", "https://example.org") }, 403},
		{"empty origin", func(r *http.Request) { r.Header.Set("Origin", "") }, 403},
		{"host", func(r *http.Request) { r.Host = "localhost" }, 403},
		{"path", func(r *http.Request) { r.URL.Path = "/other" }, 404},
		{"query", func(r *http.Request) { r.URL.RawQuery = "test=1" }, 404},
		{"get", func(r *http.Request) { r.Method = http.MethodGet }, 405},
		{"bad type", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415},
		{"unsupported version", func(r *http.Request) { r.Header.Set("MCP-Protocol-Version", "bad") }, 400},
	} {
		t.Run(tc.name, func(t *testing.T) { postMCP(t, s, write, tc.change, tc.status) })
	}
	for _, in := range []string{"[1]", write + write, strings.Replace(write, `"id":1`, `"id":null`, 1), strings.Replace(write, "2.0", "1.0", 1)} {
		postMCP(t, s, in, nil, 400)
	}
	postMCP(t, s, strings.Repeat(" ", 1<<20)+write, nil, 413)
	postMCP(t, s, strings.Replace(write, `"id":1,`, "", 1), nil, 202)
	if w.gotOp != "" {
		t.Fatal("malformed or unauthorized write reached bridge")
	}
	postMCP(t, s, write, nil, 200)
	if w.gotOp != "goal_set" || w.gotSource != "mcp" {
		t.Fatal("authorized write not forwarded")
	}
}

type largeReader struct{ fakeReader }

func (largeReader) Timeline(ctx context.Context, _ string) (agentread.TimelineResult, error) {
	return fakeReader{}.Timeline(ctx, strings.Repeat("x", 1<<20))
}

func TestHTTPBoundsReply(t *testing.T) {
	s := testHTTP(t, largeReader{}, &fakeWriter{})
	data := postMCP(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"timeline"}}`, nil, 200)
	if len(data) > 1<<20 || decodeResp(t, data).Error == nil {
		t.Fatal("oversized response not bounded")
	}
}

type closingReader struct {
	fakeReader
	started, canceled, release chan struct{}
}

func (r closingReader) Timeline(ctx context.Context, day string) (agentread.TimelineResult, error) {
	close(r.started)
	<-ctx.Done()
	close(r.canceled)
	<-r.release
	return agentread.TimelineResult{}, ctx.Err()
}

func TestHTTPCloseDrainsReaderBeforeReturning(t *testing.T) {
	r := closingReader{fakeReader{}, make(chan struct{}), make(chan struct{}), make(chan struct{})}
	s := testHTTP(t, r, &fakeWriter{})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", s.URL(), strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"timeline"}}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", s.Authorization())
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	done := make(chan struct{})
	go func() {
		defer close(done)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close()
		}
	}()
	select {
	case <-r.started:
	case <-ctx.Done():
		close(r.release)
		t.Fatal("no read")
	}
	closed := make(chan struct{})
	go func() { s.Close(); close(closed) }()
	select {
	case <-r.canceled:
	case <-ctx.Done():
		close(r.release)
		t.Fatal("missing cancellation")
	}
	select {
	case <-closed:
		t.Error("Close returned with an active reader")
	case <-time.After(30 * time.Millisecond):
	}
	close(r.release)
	<-closed
	<-done
	if s.URL() != "" {
		t.Fatal("advertising closed listener")
	}
}
