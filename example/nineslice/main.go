package main

import (
	"fmt"
	"image"
	"image/draw"

	frame "github.com/arran4/golang-frame"
	"github.com/arran4/golang-frame/frames"
)

func main() {
	def := frames.Win95Window
	l, t, r, b := def.Insets()
	minSz := def.MinSize()
	fmt.Printf("Win95Window insets=(%d,%d,%d,%d) minSize=%v\n", l, t, r, b, minSz)

	// 1. Standard destination rectangle with non-zero origin
	dest := image.Rect(20, 10, 260, 130)
	layout := frame.ComputeNineSlice(dest, def.Image.Bounds(), def.Middle)
	fmt.Printf("Standard layout clamped=%v content=%v parts=%d\n", layout.Clamped, layout.Content, len(layout.Parts))

	// Render the preset nine-slice frame onto an image.RGBA
	dst := image.NewRGBA(dest)
	fr := frame.NewFrame(dest, def.Image, def.Middle, frame.Stretched)
	draw.Draw(dst, dst.Bounds(), fr, dst.Bounds().Min, draw.Over)
	fmt.Printf("Rendered standard frame content bounds=%v\n", fr.MiddleRect())

	// 2. Compact destination smaller than minimum borders clamps cleanly without inverted bounds
	compactDest := image.Rect(0, 0, 4, 4)
	compact := frame.ComputeNineSlice(compactDest, def.Image.Bounds(), def.Middle)
	fmt.Printf("Compact layout clamped=%v content=%v empty=%v\n", compact.Clamped, compact.Content, compact.Content.Empty())
}
