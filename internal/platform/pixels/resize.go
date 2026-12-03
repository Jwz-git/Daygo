// Package pixels contains platform-independent pixel transformations.
package pixels

import (
	"context"
	"fmt"
	"image"
	"image/draw"
)

// Nearest preserves nearest-neighbour sampling and premultiplied RGBA output.
// Typed reads avoid allocating a boxed color for every opaque PNG pixel.
func Nearest(ctx context.Context, src image.Image, width, height int) (*image.RGBA, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if src == nil || width <= 0 || height <= 0 {
		return nil, fmt.Errorf("resize: invalid image dimensions")
	}
	bounds := src.Bounds()
	if bounds.Empty() {
		return nil, fmt.Errorf("resize: empty source")
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		sy := bounds.Min.Y + y*bounds.Dy()/height
		if width == bounds.Dx() && height == bounds.Dy() {
			draw.Draw(dst, image.Rect(0, y, width, y+1), src, image.Pt(bounds.Min.X, sy), draw.Src)
			continue
		}
		switch s := src.(type) {
		case *image.RGBA:
			for x := 0; x < width; x++ {
				dst.SetRGBA(x, y, s.RGBAAt(bounds.Min.X+x*bounds.Dx()/width, sy))
			}
		case *image.NRGBA:
			for x := 0; x < width; x++ {
				c := s.NRGBAAt(bounds.Min.X+x*bounds.Dx()/width, sy)
				r, g, b, a := c.RGBA()
				i := dst.PixOffset(x, y)
				dst.Pix[i] = uint8(r >> 8)
				dst.Pix[i+1] = uint8(g >> 8)
				dst.Pix[i+2] = uint8(b >> 8)
				dst.Pix[i+3] = uint8(a >> 8)
			}
		default:
			for x := 0; x < width; x++ {
				dst.Set(x, y, src.At(bounds.Min.X+x*bounds.Dx()/width, sy))
			}
		}
	}
	return dst, nil
}
