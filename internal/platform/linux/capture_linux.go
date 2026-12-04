package linux

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Jwz-git/Daygo/internal/perf"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/pixels"
	"github.com/godbus/dbus/v5"
)

const captureBus = "org.gnome.Shell"
const capturePath dbus.ObjectPath = "/io/github/jwz_git/Daygo/Capture"
const captureInterface = "io.github.jwz_git.Daygo.Capture1"
const maxCaptureBytes = 32 << 20
const maxCapturePixels = 32 << 20

// Capture uses the explicitly enabled GNOME extension. No streaming fallback.
// Each JPEG is a complete, independently cleanable one-frame segment.
type Capture struct {
	exchange func(context.Context, []string, bool) (string, []byte, error)
}

func NewCapture() *Capture                                { return &Capture{exchange: captureExchange} }
func captureFailure(code platform.CaptureErrorCode) error { return &platform.CaptureError{Code: code} }

func (c *Capture) Capture(ctx context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	if err := ctx.Err(); err != nil {
		return platform.CaptureResult{}, err
	}
	if err := req.Validate(); err != nil {
		return platform.CaptureResult{}, err
	}
	segmentPath := ""
	if req.SegmentDirectory != "" {
		var nonce [16]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			return platform.CaptureResult{}, captureFailure(platform.CaptureIO)
		}
		segmentPath = "staging/" + hex.EncodeToString(nonce[:]) + ".jpg"
		req.OutputPath = filepath.Join(req.SegmentDirectory, filepath.FromSlash(segmentPath))
		if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0700); err != nil {
			return platform.CaptureResult{}, captureFailure(platform.CaptureIO)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	finishbridge := perf.Start(ctx, "bridge")
	status, data, err := c.exchange(ctx, req.BlockedApplicationIDs, req.ShowsCursor)
	finishbridge(err == nil)
	if ctx.Err() != nil {
		return platform.CaptureResult{}, ctx.Err()
	}
	if err != nil {
		return platform.CaptureResult{}, err
	}
	if status == string(platform.CaptureBlocked) {
		if segmentPath == "" {
			return platform.CaptureResult{Outcome: platform.CaptureBlocked}, nil
		}
		width := req.TargetHeight * 16 / 9
		if width < 1 {
			width = 1
		}
		if int64(width)*int64(req.TargetHeight) > maxCapturePixels {
			return platform.CaptureResult{}, captureFailure(platform.CaptureInvalidArgument)
		}
		size, err := publishJPEG(ctx, req.OutputPath, image.NewGray(image.Rect(0, 0, width, req.TargetHeight)), req.JPEGQuality)
		if err != nil {
			return platform.CaptureResult{}, captureFailure(platform.CaptureIO)
		}
		return platform.CaptureResult{Outcome: platform.CaptureBlocked, CapturedAt: time.Now(), Width: width, Height: req.TargetHeight, FileSize: size, SegmentPath: segmentPath}, nil
	}
	if status != "written" {
		code := platform.CaptureErrorCode(status)
		if !code.Valid() {
			code = platform.CaptureNative
		}
		return platform.CaptureResult{}, captureFailure(code)
	}
	if len(data) == 0 || len(data) > maxCaptureBytes {
		return platform.CaptureResult{}, captureFailure(platform.CaptureNative)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > maxCapturePixels {
		return platform.CaptureResult{}, captureFailure(platform.CaptureNative)
	}
	width := int(int64(req.TargetHeight) * int64(cfg.Width) / int64(cfg.Height))
	if width < 1 || int64(width)*int64(req.TargetHeight) > maxCapturePixels {
		return platform.CaptureResult{}, captureFailure(platform.CaptureInvalidArgument)
	}
	finishpng_decode := perf.Start(ctx, "png_decode")
	src, err := png.Decode(bytes.NewReader(data))
	finishpng_decode(err == nil)
	if err != nil {
		return platform.CaptureResult{}, captureFailure(platform.CaptureNative)
	}
	finishresize := perf.Start(ctx, "resize")
	dst, err := pixels.Nearest(ctx, src, width, req.TargetHeight)
	finishresize(err == nil)
	if err != nil {
		return platform.CaptureResult{}, err
	}
	size, err := publishJPEG(ctx, req.OutputPath, dst, req.JPEGQuality)
	if err != nil {
		if ctx.Err() != nil {
			return platform.CaptureResult{}, ctx.Err()
		}
		return platform.CaptureResult{}, captureFailure(platform.CaptureIO)
	}
	return platform.CaptureResult{Outcome: platform.CaptureWritten, CapturedAt: time.Now(), Width: width, Height: req.TargetHeight, FileSize: size, SegmentPath: segmentPath}, nil
}
func publishJPEG(ctx context.Context, path string, img image.Image, quality int) (int64, error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".daygo-capture-*.partial")
	if err != nil {
		return 0, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	finishEncode := perf.Start(ctx, "jpeg_encode")
	err = jpeg.Encode(f, img, &jpeg.Options{Quality: quality})
	finishEncode(err == nil)
	if err != nil {
		return 0, err
	}
	finishSync := perf.Start(ctx, "file_sync")
	err = f.Sync()
	finishSync(err == nil)
	if err != nil {
		return 0, err
	}
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	if err = f.Close(); err != nil {
		return 0, err
	}
	if err = ctx.Err(); err != nil {
		return 0, err
	}
	finishPublish := perf.Start(ctx, "publish")
	err = os.Link(f.Name(), path)
	finishPublish(err == nil)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
func captureToken() (string, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(dir) {
		return "", captureFailure(platform.CaptureUnsupported)
	}
	f, err := os.OpenFile(filepath.Join(dir, "daygo-capture.token"), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return "", captureFailure(platform.CaptureUnsupported)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", captureFailure(platform.CapturePermissionDenied)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Getuid()) || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() != 64 {
		return "", captureFailure(platform.CapturePermissionDenied)
	}
	data, err := io.ReadAll(io.LimitReader(f, 65))
	if err != nil || len(data) != 64 {
		return "", captureFailure(platform.CapturePermissionDenied)
	}
	for _, b := range data {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f') {
			return "", captureFailure(platform.CapturePermissionDenied)
		}
	}
	return string(data), nil
}
func bridgeCall(ctx context.Context, method string, args ...any) (*dbus.Call, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return nil, captureFailure(platform.CaptureUnsupported)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	call := conn.Object(captureBus, capturePath).CallWithContext(ctx, captureInterface+"."+method, 0, args...)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if call.Err != nil {
		var de dbus.Error
		if errors.As(call.Err, &de) {
			switch de.Name {
			case "org.freedesktop.DBus.Error.UnknownMethod", "org.freedesktop.DBus.Error.UnknownObject", "org.freedesktop.DBus.Error.ServiceUnknown":
				return nil, captureFailure(platform.CaptureUnsupported)
			}
		}
		return nil, captureFailure(platform.CaptureNative)
	}
	return call, nil
}
func captureExchange(ctx context.Context, ids []string, cursor bool) (string, []byte, error) {
	token, err := captureToken()
	if err != nil {
		return "", nil, err
	}
	if ids == nil {
		ids = []string{}
	}
	call, err := bridgeCall(ctx, "Capture", token, ids, cursor)
	if err != nil {
		return "", nil, err
	}
	var status string
	var pixels []byte
	if err = call.Store(&status, &pixels); err != nil {
		return "", nil, captureFailure(platform.CaptureABIMismatch)
	}
	return status, pixels, nil
}
func (c *Capture) ScreenRecordingPermission(ctx context.Context) (platform.PermissionState, error) {
	token, err := captureToken()
	if err != nil {
		return "", err
	}
	call, err := bridgeCall(ctx, "Status", token)
	if err != nil {
		return "", err
	}
	var version uint32
	var enabled bool
	if err = call.Store(&version, &enabled); err != nil || version != 1 {
		return "", captureFailure(platform.CaptureABIMismatch)
	}
	if !enabled {
		return platform.PermissionDenied, nil
	}
	return platform.PermissionGranted, nil
}
func (*Capture) CapturePrivacyCompatibility(context.Context) (platform.CapturePrivacyCompatibility, error) {
	return platform.CapturePrivacyCompatibility{Platform: "linux", Supported: false}, nil
}

// Every frame is already sealed; there is no long-lived encoder to finalize.
func (*Capture) CloseActiveSegment(ctx context.Context) error { return ctx.Err() }
