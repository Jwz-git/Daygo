package linux

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
)

func TestSegmentFallbackWithoutTools(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	c := NewCapture()
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) {
		return "written", captureFixture(t), nil
	}
	req := captureRequest(t)
	req.SegmentDirectory = t.TempDir()
	got, err := c.Capture(context.Background(), req)
	if err != nil || filepath.Ext(got.SegmentPath) != ".jpg" || got.FrameIndex != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	if err := c.CloseActiveSegment(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestFFmpegSegmentRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	s := segmentWriter{}
	defer s.close(context.Background())
	var path string
	for i := 0; i < 3; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 64, 48))
		for y := 0; y < 48; y++ {
			for x := 0; x < 64; x++ {
				img.SetRGBA(x, y, color.RGBA{uint8(50 + i*70), 30, 40, 255})
			}
		}
		got, ok, err := s.append(ctx, root, img, time.Now())
		if err != nil || !ok || got.FrameIndex != i || filepath.Ext(got.SegmentPath) != ".mp4" {
			t.Fatalf("frame %d: %+v %v %v", i, got, ok, err)
		}
		if i > 0 && got.SegmentPath != path {
			t.Fatal("unexpected roll")
		}
		path = got.SegmentPath
	}
	if err := s.close(ctx); err != nil {
		t.Fatal(err)
	}
	m := NewMedia(root)
	probe, err := m.ProbeSegment(ctx, path)
	if err != nil || !probe.Readable || probe.FrameCount != 3 || probe.Width != 64 || probe.Height != 48 {
		t.Fatalf("%+v %v", probe, err)
	}
	for i := 0; i < 3; i++ {
		data, err := m.DecodeFrame(ctx, platform.DecodeRequest{SegmentPath: path, FrameIndex: i, MaxPixelSize: 32})
		if err != nil {
			t.Fatal(err)
		}
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 24 {
			t.Fatal("thumbnail size changed")
		}
		r, _, _, _ := img.At(10, 10).RGBA()
		want := 50 + i*70
		if value := int(r >> 8); value < want-10 || value > want+10 {
			t.Fatalf("frame %d decoded wrong pixels: red=%d", i, value)
		}
	}
	if _, err := m.DecodeFrame(ctx, platform.DecodeRequest{SegmentPath: path, FrameIndex: 3}); err == nil {
		t.Fatal("accepted nonexistent frame")
	}
	if _, err := m.ReadAnalysisSegment(ctx, path, 3, 1<<20); err != nil {
		t.Fatal(err)
	}
}

func TestFFmpegSegmentRollingAndRedaction(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	s := segmentWriter{}
	defer s.close(context.Background())
	now := time.Now()
	first, ok, err := s.append(ctx, root, image.NewGray(image.Rect(0, 0, 64, 48)), now)
	if !ok || err != nil {
		t.Fatalf("%v %v", ok, err)
	}
	if _, err := NewMedia(root).ProbeSegment(ctx, first.SegmentPath); err == nil {
		t.Fatal("active segment was readable")
	}
	second, ok, err := s.append(ctx, root, image.NewGray(image.Rect(0, 0, 64, 48)), now.Add(600*time.Second))
	if !ok || err != nil || second.FrameIndex != 0 || second.SegmentPath == first.SegmentPath {
		t.Fatalf("time roll: %+v %v", second, err)
	}
	third, ok, err := s.append(ctx, root, image.NewGray(image.Rect(0, 0, 80, 48)), now.Add(601*time.Second))
	if !ok || err != nil || third.FrameIndex != 0 || third.SegmentPath == second.SegmentPath {
		t.Fatalf("size roll: %+v %v", third, err)
	}
	if err := s.close(ctx); err != nil {
		t.Fatal(err)
	}
	m := NewMedia(root)
	for _, frame := range []platform.CaptureResult{first, second, third} {
		data, err := m.DecodeFrame(ctx, platform.DecodeRequest{SegmentPath: frame.SegmentPath})
		if err != nil {
			t.Fatal(err)
		}
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		r, g, b, _ := img.At(10, 10).RGBA()
		if r+g+b > 3*1024 {
			t.Fatal("redacted frame is not black")
		}
	}
}

func TestEncoderCancellationReapsAndKeepsFailure(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "encoder")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nexec /bin/sleep 60\n"), 0700); err != nil {
		t.Fatal(err)
	}
	s := segmentWriter{checked: true, probeWidth: 1920, probeHeight: 1080, binary: binary, codec: segmentCodec{name: "libx264"}}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, _, err := s.append(ctx, t.TempDir(), image.NewRGBA(image.Rect(0, 0, 1920, 1080)), time.Now())
	if err == nil {
		t.Fatal("stalled encoder accepted frame")
	}
	if err := s.close(context.Background()); err == nil {
		t.Fatal("lost finalize failure")
	}
	if s.active != nil {
		t.Fatal("encoder not reaped")
	}
	if err := s.close(context.Background()); err == nil {
		t.Fatal("retry falsely finalized damaged segment")
	}
}

func TestLinuxMediaRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "private.jpg")
	if err := os.WriteFile(outside, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link.jpg")); err != nil {
		t.Fatal(err)
	}
	m := NewMedia(root)
	for _, path := range []string{"../private.jpg", outside, "link.jpg", "http://example.com/frame.mp4"} {
		if _, err := m.DecodeFrame(context.Background(), platform.DecodeRequest{SegmentPath: path}); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
}

func TestFFmpegStaticSequenceDiskSize(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	s := segmentWriter{}
	defer s.close(context.Background())
	img := image.NewRGBA(image.Rect(0, 0, 640, 360))
	for y := 0; y < 360; y++ {
		for x := 0; x < 640; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8((x / 8) * 31), uint8((y / 8) * 23), uint8((x + y) / 8), 255})
		}
	}
	var baseline bytes.Buffer
	if err := jpeg.Encode(&baseline, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	var result platform.CaptureResult
	for i := 0; i < 60; i++ {
		var ok bool
		var err error
		result, ok, err = s.append(ctx, root, img, time.Now())
		if !ok || err != nil {
			t.Fatalf("%v %v", ok, err)
		}
	}
	if err := s.close(ctx); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(root, result.SegmentPath))
	if err != nil {
		t.Fatal(err)
	}
	jpegBytes := int64(baseline.Len() * 60)
	if info.Size() >= jpegBytes {
		t.Fatalf("static sequence did not shrink: MP4 %d JPEG %d", info.Size(), jpegBytes)
	}
	t.Logf("synthetic 60-frame 640x360 sequence: codec=%s JPEG=%d MP4=%d bytes (%.1f%% smaller); not a desktop estimate", s.codec.name, jpegBytes, info.Size(), 100*(1-float64(info.Size())/float64(jpegBytes)))
}

func TestEncoderCloseTimeout(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "encoder")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nexec /bin/sleep 60\n"), 0700); err != nil {
		t.Fatal(err)
	}
	s := segmentWriter{binary: binary, codec: segmentCodec{name: "libx264"}}
	if err := s.start(t.TempDir(), 64, 48, time.Now()); err != nil {
		t.Fatal(err)
	}
	p := s.active
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := s.close(ctx); err == nil {
		t.Fatal("hung finalizer reported success")
	}
	select {
	case <-p.done:
	default:
		t.Fatal("child process still running")
	}
}

func TestFFmpegBlockedCaptureSegment(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	c := NewCapture()
	defer c.CloseActiveSegment(context.Background())
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) { return "blocked", nil, nil }
	req := captureRequest(t)
	req.SegmentDirectory = t.TempDir()
	req.TargetHeight = 36
	got, err := c.Capture(context.Background(), req)
	if err != nil || got.Outcome != platform.CaptureBlocked || filepath.Ext(got.SegmentPath) != ".mp4" {
		t.Fatalf("%+v %v", got, err)
	}
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) { return "privacy_unsupported", nil, nil }
	if _, err := c.Capture(context.Background(), req); err == nil {
		t.Fatal("privacy refusal accepted")
	}
	if c.segments.active != nil {
		t.Fatal("bridge refusal left segment open")
	}
	if err := c.CloseActiveSegment(context.Background()); err != nil {
		t.Fatal(err)
	}
	data, err := NewMedia(req.SegmentDirectory).DecodeFrame(context.Background(), platform.DecodeRequest{SegmentPath: got.SegmentPath})
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r+g+b > 3*1024 {
				t.Fatal("private placeholder contains nonblack pixels")
			}
		}
	}
}

func TestFFmpegFrameLimitDirectoryAndOddSize(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	nextRoot := t.TempDir()
	s := segmentWriter{}
	defer s.close(context.Background())
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	now := time.Now()
	var first, last platform.CaptureResult
	for i := 0; i <= 600; i++ {
		got, ok, err := s.append(ctx, root, img, now)
		if !ok || err != nil {
			t.Fatalf("frame %d: %v %v", i, ok, err)
		}
		if i == 0 {
			first = got
		}
		if got.FrameIndex != i%600 {
			t.Fatalf("frame %d has index %d", i, got.FrameIndex)
		}
		last = got
	}
	if first.SegmentPath == last.SegmentPath {
		t.Fatal("600-frame limit did not roll")
	}
	probe, err := NewMedia(root).ProbeSegment(ctx, first.SegmentPath)
	if err != nil || probe.FrameCount != 600 {
		t.Fatalf("%+v %v", probe, err)
	}
	moved, ok, err := s.append(ctx, nextRoot, img, now)
	if !ok || err != nil || moved.FrameIndex != 0 {
		t.Fatalf("directory roll: %+v %v", moved, err)
	}
	probe, err = NewMedia(root).ProbeSegment(ctx, last.SegmentPath)
	if err != nil || probe.FrameCount != 1 {
		t.Fatalf("old root not finalized: %+v %v", probe, err)
	}
	if _, ok, err := s.append(ctx, nextRoot, image.NewRGBA(image.Rect(0, 0, 17, 16)), now); err != nil || ok {
		t.Fatalf("odd size did not request JPEG fallback: %v %v", ok, err)
	}
	probe, err = NewMedia(nextRoot).ProbeSegment(ctx, moved.SegmentPath)
	if err != nil || probe.FrameCount != 1 {
		t.Fatalf("odd size left active video: %+v %v", probe, err)
	}
}
