package linux

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/pixels"
)

func jpegCapture() *Capture { c := NewCapture(); c.segments.disabled = true; return c }

func captureFixture(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 30), uint8(y * 40), 100, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func captureRequest(t *testing.T) platform.CaptureRequest {
	return platform.CaptureRequest{OutputPath: filepath.Join(t.TempDir(), "frame.jpg"), ImageFormat: platform.CaptureImageJPEG, TargetHeight: 3, JPEGQuality: 80}
}

// The optimized path must preserve the previous nearest-neighbor JPEG bytes,
// including alpha conversion and images with non-zero origins.
func TestResizeCapturePreservesJPEG(t *testing.T) {
	for _, src := range []image.Image{
		image.NewRGBA(image.Rect(2, 3, 10, 9)),
		image.NewNRGBA(image.Rect(2, 3, 10, 9)),
		image.NewGray(image.Rect(2, 3, 10, 9)),
	} {
		mutable := src.(interface{ Set(int, int, color.Color) })
		for y := 3; y < 9; y++ {
			for x := 2; x < 10; x++ {
				mutable.Set(x, y, color.NRGBA{uint8(x * 25), uint8(y * 20), 100, uint8(80 + x*15)})
			}
		}
		for _, size := range []image.Point{{4, 3}, {8, 6}, {16, 12}} {
			want := image.NewRGBA(image.Rect(0, 0, size.X, size.Y))
			for y := 0; y < size.Y; y++ {
				for x := 0; x < size.X; x++ {
					want.Set(x, y, src.At(2+x*8/size.X, 3+y*6/size.Y))
				}
			}
			got, err := resizeCapture(context.Background(), src, size.X, size.Y)
			if err != nil {
				t.Fatal(err)
			}
			var expected, actual bytes.Buffer
			if err := jpeg.Encode(&expected, want, &jpeg.Options{Quality: 85}); err != nil {
				t.Fatal(err)
			}
			if err := jpeg.Encode(&actual, got, &jpeg.Options{Quality: 85}); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(expected.Bytes(), actual.Bytes()) {
				t.Fatalf("JPEG changed for %T at %v", src, size)
			}
		}
	}
}

func TestResizeCaptureReusesSameSizeAndCancels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 6))
	got, err := resizeCapture(context.Background(), src, 8, 6)
	if err != nil || got != src {
		t.Fatal("same-size image was copied", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := resizeCapture(ctx, src, 4, 3); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func BenchmarkResizeCapture(b *testing.B) {
	src := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	b.Run("copy", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := pixels.Nearest(context.Background(), src, 1920, 1080); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("borrow", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := resizeCapture(context.Background(), src, 1920, 1080); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestCaptureWritesJPEGAndNeverOverwrites(t *testing.T) {
	c := jpegCapture()
	pixels := captureFixture(t)
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) { return "written", pixels, nil }
	req := captureRequest(t)
	got, err := c.Capture(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Width != 4 || got.Height != 3 || got.FileSize == 0 || got.Outcome != platform.CaptureWritten {
		t.Fatalf("result: %+v", got)
	}
	data, err := os.ReadFile(req.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 4 || cfg.Height != 3 {
		t.Fatalf("jpeg: %+v %v", cfg, err)
	}
	if _, err = c.Capture(context.Background(), req); err == nil {
		t.Fatal("overwrote frame")
	}
	after, _ := os.ReadFile(req.OutputPath)
	if !bytes.Equal(after, data) {
		t.Fatal("changed frame")
	}
	entries, _ := os.ReadDir(filepath.Dir(req.OutputPath))
	if len(entries) != 1 {
		t.Fatal("temporary file leaked")
	}
}
func TestCaptureRefusesUnsafeReplies(t *testing.T) {
	for _, status := range []string{"blocked", "privacy_unsupported", "permission_denied", "unsupported", "native", "bogus", "written"} {
		t.Run(status, func(t *testing.T) {
			c := jpegCapture()
			c.exchange = func(context.Context, []string, bool) (string, []byte, error) {
				return status, []byte("not pixels"), nil
			}
			req := captureRequest(t)
			got, err := c.Capture(context.Background(), req)
			if status == "blocked" {
				if err != nil || got.Outcome != platform.CaptureBlocked {
					t.Fatalf("%+v %v", got, err)
				}
			} else if err == nil {
				t.Fatal("unsafe success")
			}
			if _, err := os.Stat(req.OutputPath); !os.IsNotExist(err) {
				t.Fatal("unsafe output exists")
			}
		})
	}
}
func TestCaptureCancellationAndValidation(t *testing.T) {
	c := jpegCapture()
	calls := 0
	ctx, cancel := context.WithCancel(context.Background())
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) {
		calls++
		cancel()
		return "written", captureFixture(t), nil
	}
	req := captureRequest(t)
	if _, err := c.Capture(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
	if _, err := os.Stat(req.OutputPath); !os.IsNotExist(err) {
		t.Fatal("wrote canceled frame")
	}
	req.OutputPath = "relative.jpg"
	if _, err := c.Capture(context.Background(), req); err == nil {
		t.Fatal("accepted relative path")
	}
	if calls != 1 {
		t.Fatal("invalid request reached bridge")
	}
}
func TestCaptureForwardsPrivacy(t *testing.T) {
	c := jpegCapture()
	req := captureRequest(t)
	req.BlockedApplicationIDs = []string{"private.desktop"}
	c.exchange = func(_ context.Context, ids []string, _ bool) (string, []byte, error) {
		if len(ids) != 1 || ids[0] != "private.desktop" {
			t.Fatal("privacy list lost")
		}
		return "privacy_unsupported", nil, nil
	}
	_, err := c.Capture(context.Background(), req)
	var ce *platform.CaptureError
	if !errors.As(err, &ce) || ce.Code != platform.CapturePrivacyUnsupported {
		t.Fatalf("privacy: %v", err)
	}
}

func TestSingleFrameSegmentsAndBlockedPlaceholder(t *testing.T) {
	for _, status := range []string{"written", "blocked"} {
		t.Run(status, func(t *testing.T) {
			c := jpegCapture()
			c.exchange = func(context.Context, []string, bool) (string, []byte, error) { return status, captureFixture(t), nil }
			req := captureRequest(t)
			req.OutputPath = ""
			req.SegmentDirectory = t.TempDir()
			got, err := c.Capture(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if !platform.ValidSegmentPath(got.SegmentPath) || got.FrameIndex != 0 || got.FileSize == 0 {
				t.Fatalf("segment: %+v", got)
			}
			data, err := os.ReadFile(filepath.Join(req.SegmentDirectory, got.SegmentPath))
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width != got.Width || cfg.Height != got.Height {
				t.Fatalf("metadata: %+v %+v %v", got, cfg, err)
			}
			if status == "blocked" && got.Outcome != platform.CaptureBlocked {
				t.Fatal("lost redaction")
			}
			if err := c.CloseActiveSegment(context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCaptureTokenPermissionsAndSymlink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	path := filepath.Join(dir, "daygo-capture.token")
	token := bytes.Repeat([]byte("a"), 64)
	if err := os.WriteFile(path, token, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := captureToken(); err != nil || got != string(token) {
		t.Fatal("valid token rejected")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := captureToken(); err == nil {
		t.Fatal("accepted publicly readable token")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, token, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if _, err := captureToken(); err == nil {
		t.Fatal("followed token symlink")
	}
}
func TestCaptureRejectsPNGDimensionBomb(t *testing.T) {
	pixels := captureFixture(t)
	binary.BigEndian.PutUint32(pixels[16:20], 65535)
	binary.BigEndian.PutUint32(pixels[20:24], 65535)
	binary.BigEndian.PutUint32(pixels[29:33], crc32.ChecksumIEEE(pixels[12:29]))
	c := jpegCapture()
	c.exchange = func(context.Context, []string, bool) (string, []byte, error) { return "written", pixels, nil }
	req := captureRequest(t)
	if _, err := c.Capture(context.Background(), req); err == nil {
		t.Fatal("accepted oversized decode allocation")
	}
	if _, err := os.Stat(req.OutputPath); !os.IsNotExist(err) {
		t.Fatal("wrote oversized frame")
	}
}
