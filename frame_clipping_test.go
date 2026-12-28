package frame

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestNineSliceClippedPixels(t *testing.T) {
	base := patternedImage{image.Rect(10, 20, 16, 24)}
	middle := image.Rect(12, 21, 14, 23)
	// Each axis lists absolute source coordinates, independent of Layout and At.
	for _, tc := range []struct {
		name    string
		mode    BorderMode
		clamped bool
		content image.Rectangle
		xs, ys  []int
	}{
		{"repeat", Repeating, false, image.Rect(-2, 8, 2, 12), []int{10, 11, 12, 13, 12, 13, 14, 15}, []int{20, 21, 22, 21, 22, 23}},
		{"stretch", Stretched, false, image.Rect(-2, 8, 2, 12), []int{10, 11, 12, 12, 13, 13, 14, 15}, []int{20, 21, 21, 22, 22, 23}},
		// At the exact border minimum the center is empty without clamping.
		{"minimum", Repeating, false, image.Rect(-2, 8, -2, 12), []int{10, 11, 14, 15}, []int{20, 21, 22, 21, 22, 23}},
		// Three columns split into one left and two right, with no center.
		{"compact repeat", Repeating, true, image.Rect(-3, 8, -3, 12), []int{10, 14, 15}, []int{20, 21, 22, 21, 22, 23}},
		{"compact stretch", Stretched, true, image.Rect(-3, 8, -3, 12), []int{10, 14, 15}, []int{20, 21, 21, 22, 22, 23}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dest := image.Rect(-4, 7, -4+len(tc.xs), 7+len(tc.ys))
			f := NewFrame(dest, base, middle, tc.mode)
			layout := f.Layout()
			if layout.Content != tc.content || layout.Clamped != tc.clamped || layout.Parts[4].Dst != tc.content {
				t.Fatalf("content %v, center %v, clamped %v; want %v, clamped %v", layout.Content, layout.Parts[4].Dst, layout.Clamped, tc.content, tc.clamped)
			}
			// Request an extra pixel on every side. draw.Src must preserve the guard ring.
			bounds := dest.Inset(-1)
			out := image.NewRGBA(bounds)
			guard := color.RGBA{R: 255, A: 255}
			draw.Draw(out, bounds, image.NewUniform(guard), image.Point{}, draw.Src)
			draw.Draw(out, bounds, f, bounds.Min, draw.Src)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					want := guard
					if image.Pt(x, y).In(dest) {
						want = base.At(tc.xs[x-dest.Min.X], tc.ys[y-dest.Min.Y]).(color.RGBA)
					}
					if got := out.RGBAAt(x, y); got != want {
						t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}
