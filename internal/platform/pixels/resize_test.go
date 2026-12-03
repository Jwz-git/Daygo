package pixels

import (
	"context"
	"errors"
	"image"
	"image/color"
	"testing"
)

func reference(src image.Image, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	r := src.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, src.At(r.Min.X+x*r.Dx()/w, r.Min.Y+y*r.Dy()/h))
		}
	}
	return dst
}
func TestNearestMatchesReference(t *testing.T) {
	bounds := image.Rect(3, 5, 12, 12)
	rgba := image.NewRGBA(bounds)
	nrgba := image.NewNRGBA(bounds)
	gray := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBA{uint8(x * 19), uint8(y * 23), 37, []uint8{0, 1, 127, 254, 255}[(x+y)%5]}
			rgba.Set(x, y, c)
			nrgba.Set(x, y, c)
			gray.Set(x, y, c)
		}
	}
	for _, src := range []image.Image{rgba, nrgba, gray, rgba.SubImage(image.Rect(4, 6, 10, 11)), nrgba.SubImage(image.Rect(4, 6, 10, 11))} {
		for _, size := range [][2]int{{4, 3}, {15, 11}, {src.Bounds().Dx(), src.Bounds().Dy()}} {
			got, err := Nearest(context.Background(), src, size[0], size[1])
			if err != nil {
				t.Fatal(err)
			}
			want := reference(src, size[0], size[1])
			for y := 0; y < size[1]; y++ {
				for x := 0; x < size[0]; x++ {
					if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
						t.Fatalf("%T size %v at %d,%d", src, size, x, y)
					}
				}
			}
		}
	}
}
func TestNearestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Nearest(ctx, image.NewRGBA(image.Rect(0, 0, 2, 2)), 1, 1); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func BenchmarkNearest(b *testing.B) {
	for _, size := range [][2]int{{1920, 1080}, {3840, 2160}} {
		src := image.NewRGBA(image.Rect(0, 0, size[0], size[1]))
		name := "1080p"
		if size[0] == 3840 {
			name = "4k"
		}
		b.Run(name+"/reference", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = reference(src, 1920, 1080)
			}
		})
		b.Run(name+"/optimized", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_, err := Nearest(context.Background(), src, 1920, 1080)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
