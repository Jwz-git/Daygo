package linux

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Jwz-git/Daygo/internal/perf"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/recorder"
	"github.com/Jwz-git/Daygo/internal/settings"
	"github.com/Jwz-git/Daygo/internal/storage"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestCaptureRecorderRoundTrip(t *testing.T) {
	c := jpegCapture()
	pixels := captureFixture(t)
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) { return "written", pixels, nil }
	recorderRoundTrip(t, c)
}
func TestFFmpegCaptureRecorderRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe unavailable")
	}
	c := NewCapture()
	pixels := captureFixture(t)
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) { return "written", pixels, nil }
	recorderRoundTrip(t, c)
	if c.segments.binary == "" {
		t.Fatal("expected actual MP4 encoding")
	}
}

func TestGNOMERecorderSmoke(t *testing.T) {
	if os.Getenv("DAYGO_GNOME_CAPTURE_SMOKE") != "1" {
		t.Skip("requires explicitly enabled isolated GNOME session")
	}
	recorderRoundTrip(t, NewCapture())
}
func recorderRoundTrip(t *testing.T, c *Capture) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dir := t.TempDir()
	store, err := storage.Open(ctx, storage.Options{Dir: dir, CaptureOwnerRequested: true})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	tracePath := filepath.Join(dir, "performance.jsonl")
	trace, err := perf.Open(tracePath, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer trace.Close()
	root := filepath.Join(dir, "recordings")
	r, err := recorder.New(recorder.Config{Diagnostics: trace, Capture: c, Store: store.Captures(), Directory: root, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 30}})
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		frames, err := store.Captures().FramesInRange(ctx, 0, time.Now().Unix()+1, 100)
		if err != nil {
			t.Fatal(err)
		}
		if len(frames) >= 3 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("recorder did not commit three frames: %v", r.LastError())
		case <-ticker.C:
		}
	}
	if err = r.Pause(0); err != nil {
		t.Fatal(err)
	}
	if r.State() != recorder.StatePaused || r.ActiveSegmentPath() != "" {
		t.Fatal("pause did not finalize segment")
	}
	if err = r.Stop(); err != nil {
		t.Fatal(err)
	}
	if r.State() != recorder.StateIdle {
		t.Fatal("stop did not reach idle")
	}
	paths, err := filepath.Glob(filepath.Join(root, "staging", "*.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	videos, err := filepath.Glob(filepath.Join(root, "segments", "*.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	paths = append(paths, videos...)
	media := NewMedia(root)
	totalFrames := 0
	for _, p := range paths {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			t.Fatal(err)
		}
		probe, err := media.ProbeSegment(ctx, rel)
		if err != nil || !probe.Readable {
			t.Fatalf("probe: %+v %v", probe, err)
		}
		totalFrames += probe.FrameCount
		for i := 0; i < probe.FrameCount; i++ {
			if _, err = media.DecodeFrame(ctx, platform.DecodeRequest{SegmentPath: rel, FrameIndex: i}); err != nil {
				t.Fatal(err)
			}
		}
	}
	frames, err := store.Captures().FramesInRange(ctx, 0, time.Now().Unix()+1, 100)
	if err != nil || totalFrames < 3 || len(frames) != totalFrames {
		t.Fatalf("frames=%d stored=%d: %v", totalFrames, len(frames), err)
	}
	if err := trace.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		var event perf.Event
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		if event.Success {
			counts[event.Phase]++
		}
	}
	phases := []string{"bridge", "png_decode", "resize", "db_begin", "db_commit", "frame_committed", "capture"}
	if len(videos) == 0 {
		phases = append(phases, "jpeg_encode", "file_sync", "publish")
	}
	for _, phase := range phases {
		if counts[phase] != totalFrames {
			t.Fatalf("phase %s: %d records for %d frames", phase, counts[phase], totalFrames)
		}
	}
	t.Logf("committed and decoded %d frames in %d segments; pause and stop finalized", totalFrames, len(paths))
}
