// Package perf provides opt-in, bounded, content-free capture diagnostics.
package perf

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"runtime/metrics"
	"sync"
	"time"
)

var ErrUnavailable = errors.New("performance diagnostics unavailable")
var ErrCapacity = errors.New("performance diagnostics capacity reached")

type Event struct {
	Version    int       `json:"version"`
	Time       time.Time `json:"time"`
	PID        int       `json:"pid"`
	CaptureID  uint64    `json:"capture_id"`
	Phase      string    `json:"phase"`
	DurationMS float64   `json:"duration_ms"`
	Success    bool      `json:"success"`
	AllocBytes *uint64   `json:"process_alloc_bytes_total,omitempty"`
	HeapBytes  *uint64   `json:"process_heap_bytes,omitempty"`
	GCCycles   *uint64   `json:"process_gc_cycles_total,omitempty"`
}
type Recorder struct {
	mu        sync.Mutex
	file      *os.File
	remaining int64
	next      uint64
	err       error
}

func Open(path string, limit int64) (*Recorder, error) {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return nil, ErrUnavailable
	}
	return &Recorder{file: f, remaining: limit}, nil
}
func (r *Recorder) write(e Event) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil || r.file == nil {
		return
	}
	b, err := json.Marshal(e)
	if err != nil {
		r.err = ErrUnavailable
		return
	}
	b = append(b, '\n')
	if int64(len(b)) > r.remaining {
		r.err = ErrCapacity
		return
	}
	n, err := r.file.Write(b)
	r.remaining -= int64(n)
	if err != nil {
		r.err = ErrUnavailable
	}
}
func (r *Recorder) Close() error {
	if r == nil {
		return nil
	}
	r.write(Event{Version: 1, Time: time.Now().UTC(), PID: os.Getpid(), Phase: "session_end", Success: true})
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file != nil {
		if r.file.Close() != nil && r.err == nil {
			r.err = ErrUnavailable
		}
		r.file = nil
	}
	return r.err
}

type contextKey struct{}
type capture struct {
	recorder *Recorder
	id       uint64
}

func BeginCapture(ctx context.Context, r *Recorder) (context.Context, func(bool)) {
	if r == nil {
		return ctx, func(bool) {}
	}
	r.mu.Lock()
	r.next++
	id := r.next
	r.mu.Unlock()
	ctx = context.WithValue(ctx, contextKey{}, capture{r, id})
	return ctx, Start(ctx, "capture")
}
func Start(ctx context.Context, phase string) func(bool) {
	c, ok := ctx.Value(contextKey{}).(capture)
	if !ok {
		return func(bool) {}
	}
	switch phase {
	case "capture", "frame_committed", "bridge", "png_decode", "resize", "jpeg_encode", "file_sync", "publish", "db_begin", "db_commit":
	default:
		return func(bool) {}
	}
	start := time.Now()
	return func(success bool) {
		e := Event{Version: 1, Time: time.Now().UTC(), PID: os.Getpid(), CaptureID: c.id, Phase: phase, DurationMS: float64(time.Since(start)) / float64(time.Millisecond), Success: success}
		if phase == "capture" {
			samples := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}, {Name: "/memory/classes/heap/objects:bytes"}, {Name: "/gc/cycles/total:gc-cycles"}}
			metrics.Read(samples)
			a, h, g := samples[0].Value.Uint64(), samples[1].Value.Uint64(), samples[2].Value.Uint64()
			e.AllocBytes = &a
			e.HeapBytes = &h
			e.GCCycles = &g
		}
		c.recorder.write(e)
	}
}
