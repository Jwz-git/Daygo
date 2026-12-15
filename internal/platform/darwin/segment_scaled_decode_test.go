//go:build darwin && cgo

package darwin

import (
	"bytes"
	"context"
	"image/color"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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
		for _, frame := range []int{0, 3, 7} {
			data, err := media.DecodeFrame(context.Background(), platform.DecodeRequest{SegmentPath: rel, FrameIndex: frame, MaxPixelSize: tc.max})
			if err != nil {
				t.Fatalf("max=%d frame=%d: %v", tc.max, frame, err)
			}
			img, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("max=%d frame=%d: %v", tc.max, frame, err)
			}
			if got := img.Bounds().Size(); got.X != tc.width || got.Y != tc.height {
				t.Fatalf("max=%d frame=%d size=%v, want %dx%d", tc.max, frame, got, tc.width, tc.height)
			}
			// Sample the flat background away from edges. Allow HEVC/JPEG
			// and color-profile variation. Black, green and blue markers have
			// disjoint ranges even at a tolerance of 64 per channel.
			pixel := color.NRGBAModel.Convert(img.At(tc.width/8, tc.height/8)).(color.NRGBA)
			for i, v := range []uint8{pixel.R, pixel.G, pixel.B} {
				want := frame * []int{37, 73, 109}[i] % 255
				if delta := int(v) - want; delta < -64 || delta > 64 {
					t.Fatalf("max=%d frame=%d unexpected background %v", tc.max, frame, pixel)
				}
			}
		}
	}
}

// Run the reader in fresh processes so the writer's peak and retained
// decoder sessions from other tests cannot mask a scaling regression.
func TestNativeScaledDecodeMemory(t *testing.T) {
	if os.Getenv("DAYGO_NATIVE_MEMORY") != "1" {
		t.Skip("set DAYGO_NATIVE_MEMORY=1 for the isolated scaled decode comparison")
	}
	if bound := os.Getenv("DAYGO_SCALED_DECODE_CHILD"); bound != "" {
		size, err := strconv.Atoi(bound)
		if err != nil {
			t.Fatal(err)
		}
		dir, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		media := NewMedia(dir)
		for i := range 120 {
			data, err := media.DecodeFrame(t.Context(), platform.DecodeRequest{
				SegmentPath: "fixture.mp4", FrameIndex: i % 8, MaxPixelSize: size,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(data) == 0 {
				t.Fatal("empty frame")
			}
		}
		return
	}

	dir := t.TempDir()
	rel := writeSynthetic1080pSegment(t, dir)
	if err := os.Rename(filepath.Join(dir, rel), filepath.Join(dir, "fixture.mp4")); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	peak := regexp.MustCompile(`(?m)^\s*(\d+)\s+peak memory footprint\s*$`)
	peaks := make(map[int][]int64)
	for range 3 {
		for _, bound := range []int{0, 256, 720} {
			cmd := exec.CommandContext(t.Context(), "/usr/bin/time", "-l", exe, "-test.run=^TestNativeScaledDecodeMemory$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "LC_ALL=C", "DAYGO_SCALED_DECODE_CHILD="+strconv.Itoa(bound))
			raw, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("bound=%d: %v\n%s", bound, err, raw)
			}
			match := peak.FindSubmatch(raw)
			if match == nil {
				t.Fatal("time omitted peak memory footprint")
			}
			n, err := strconv.ParseInt(string(match[1]), 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			peaks[bound] = append(peaks[bound], n)
			t.Logf("max=%d 120 decodes peak=%.2f MiB", bound, float64(n)/(1<<20))
		}
	}
	for _, values := range peaks {
		slices.Sort(values)
	}
	for _, bound := range []int{256, 720} {
		if peaks[bound][1] >= peaks[0][1] {
			t.Errorf("max=%d median peak %d bytes, want below full decode %d", bound, peaks[bound][1], peaks[0][1])
		}
	}
}
