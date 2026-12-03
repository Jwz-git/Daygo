package linux

import (
	"context"
	"errors"
	"github.com/Jwz-git/Daygo/internal/platform"
	"image/jpeg"
	"os"
	"testing"
	"time"
)

// Opt-in: only run in an isolated Shell with anonymous screen contents.
func TestGNOMECaptureSmoke(t *testing.T) {
	if os.Getenv("DAYGO_GNOME_CAPTURE_SMOKE") != "1" {
		t.Skip("requires explicitly enabled isolated GNOME session")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	c := NewCapture()
	p, err := c.ScreenRecordingPermission(ctx)
	if err != nil || p != platform.PermissionGranted {
		t.Fatalf("bridge permission: %v %v", p, err)
	}
	call, err := bridgeCall(ctx, "Capture", "invalid-token", []string{}, false)
	if err != nil {
		t.Fatal(err)
	}
	var status string
	var pixels []byte
	if err = call.Store(&status, &pixels); err != nil || status != "permission_denied" || len(pixels) != 0 {
		t.Fatal("unauthorized capture was not rejected")
	}
	for _, cursor := range []bool{false, true} {
		req := captureRequest(t)
		req.TargetHeight = 300
		req.ShowsCursor = cursor
		result, err := c.Capture(ctx, req)
		if err != nil {
			t.Fatalf("cursor %v: %v", cursor, err)
		}
		file, err := os.Open(req.OutputPath)
		if err != nil {
			t.Fatal(err)
		}
		img, err := jpeg.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		nonblack := false
		for y := 0; y < img.Bounds().Dy(); y += 10 {
			for x := 0; x < img.Bounds().Dx(); x += 10 {
				r, g, b, _ := img.At(x, y).RGBA()
				nonblack = nonblack || r+g+b > 0
			}
		}
		if !nonblack {
			t.Fatal("black frame")
		}
		t.Logf("cursor=%v dimensions=%dx%d decoded nonblack JPEG", cursor, result.Width, result.Height)
	}
	req := captureRequest(t)
	req.BlockedApplicationIDs = []string{"anonymous-private.desktop"}
	_, err = c.Capture(ctx, req)
	var ce *platform.CaptureError
	if !errors.As(err, &ce) || ce.Code != platform.CapturePrivacyUnsupported {
		t.Fatalf("privacy: %v", err)
	}
	if _, err = os.Stat(req.OutputPath); !os.IsNotExist(err) {
		t.Fatal("privacy output exists")
	}
}
