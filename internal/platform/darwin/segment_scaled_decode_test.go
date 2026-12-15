//go:build darwin && cgo

package darwin

import (
	"bytes"
	"context"
	"image/jpeg"
	"testing"

	"github.com/Jwz-git/Daygo/internal/platform"
)

// Thumbnails and previews are scaled by the decoder; the bounded size, aspect
// rounding and the unscaled analysis frame must match the CGContext path.
func TestScaledDecodeKeepsBoundedSizesAndFullFrames(t *testing.T) {
	media, rel := synthetic1080pSegment(t)
	for _, tc := range []struct{ max, width, height int }{
		{0, 1920, 1080},
		{256, 256, 144},
		{720, 720, 405},
		{1919, 1919, 1079}, // 1079.4375 rounds down, as downscale did.
		{4000, 1920, 1080}, // Larger bounds never upscale.
	} {
		for _, frame := range []int{0, 7} {
			data, err := media.DecodeFrame(context.Background(), platform.DecodeRequest{SegmentPath: rel, FrameIndex: frame, MaxPixelSize: tc.max})
			if err != nil {
				t.Fatalf("max=%d frame=%d: %v", tc.max, frame, err)
			}
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("max=%d frame=%d: %v", tc.max, frame, err)
			}
			if cfg.Width != tc.width || cfg.Height != tc.height {
				t.Fatalf("max=%d frame=%d size=%dx%d, want %dx%d", tc.max, frame, cfg.Width, cfg.Height, tc.width, tc.height)
			}
		}
	}
}
