package perf

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOptInPrivateBoundedTrace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	r, err := Open(path, 4096)
	if err != nil {
		t.Fatal(err)
	}
	ctx, done := BeginCapture(context.Background(), r)
	end := Start(ctx, "resize")
	end(true)
	Start(ctx, "private-window-title")(true)
	done(true)
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(path)
	if st.Mode().Perm() != 0600 {
		t.Fatal(st.Mode())
	}
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "private-window") {
		t.Fatal("arbitrary label leaked")
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 3 {
		t.Fatalf("%s", b)
	}
	var event Event
	if err = json.Unmarshal([]byte(lines[1]), &event); err != nil || event.Phase != "capture" || !event.Success || event.AllocBytes == nil {
		t.Fatalf("%+v %v", event, err)
	}
	if _, err = Open(path, 4096); err == nil {
		t.Fatal("overwrote evidence")
	}
}
func TestDisabledAndCapacity(t *testing.T) {
	ctx, done := BeginCapture(context.Background(), nil)
	Start(ctx, "resize")(true)
	done(true)
	r, err := Open(filepath.Join(t.TempDir(), "trace"), 1)
	if err != nil {
		t.Fatal(err)
	}
	ctx, done = BeginCapture(context.Background(), r)
	Start(ctx, "resize")(true)
	done(false)
	if r.Close() == nil {
		t.Fatal("capacity loss was silent")
	}
}
