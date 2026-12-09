package frame

import (
	"image"
)

// Insets describes the border thickness (in pixels) around Section 5 of a nine-slice frame.
type Insets struct {
	Left   int
	Top    int
	Right  int
	Bottom int
}

// Horizontal returns Left + Right.
func (in Insets) Horizontal() int { return in.Left + in.Right }

// Vertical returns Top + Bottom.
func (in Insets) Vertical() int { return in.Top + in.Bottom }

// NineSlicePart maps one source rectangle from the base frame image to its
// destination rectangle inside the rendered target.
type NineSlicePart struct {
	Src image.Rectangle
	Dst image.Rectangle
}

// NineSliceLayout contains the computed 9-slice parts, safe content rectangle,
// and minimum border dimensions for a destination rectangle.
type NineSliceLayout struct {
	Dest       image.Rectangle
	Content    image.Rectangle
	BaseBounds image.Rectangle
	Middle     image.Rectangle
	Insets     Insets
	MinWidth   int
	MinHeight  int
	Clamped    bool
	Parts      [9]NineSlicePart
}

// SafeInsets returns the border thickness derived from middle inside base.Bounds().
func SafeInsets(base image.Image, middle image.Rectangle) Insets {
	if base == nil {
		return Insets{}
	}
	return insetsFromBounds(base.Bounds(), middle)
}

func insetsFromBounds(baseBounds, middle image.Rectangle) Insets {
	clampedMid := middle.Intersect(baseBounds)
	if clampedMid.Empty() {
		// Preserve edge-derived offsets even if middle has zero width or height.
		left := max(0, min(middle.Min.X-baseBounds.Min.X, baseBounds.Dx()))
		top := max(0, min(middle.Min.Y-baseBounds.Min.Y, baseBounds.Dy()))
		right := max(0, min(baseBounds.Max.X-middle.Max.X, baseBounds.Dx()-left))
		bottom := max(0, min(baseBounds.Max.Y-middle.Max.Y, baseBounds.Dy()-top))
		return Insets{Left: left, Top: top, Right: right, Bottom: bottom}
	}
	return Insets{
		Left:   clampedMid.Min.X - baseBounds.Min.X,
		Top:    clampedMid.Min.Y - baseBounds.Min.Y,
		Right:  baseBounds.Max.X - clampedMid.Max.X,
		Bottom: baseBounds.Max.Y - clampedMid.Max.Y,
	}
}

// MinSize returns the minimum destination size (border left+right by top+bottom)
// required so opposite corners do not overlap or clamp.
func MinSize(base image.Image, middle image.Rectangle) image.Point {
	in := SafeInsets(base, middle)
	return image.Pt(in.Horizontal(), in.Vertical())
}

// ContentRect returns the safe interior rectangle inside dest for the given base and middle.
// If dest is smaller than the frame borders, borders are clamped proportionally so the
// returned rectangle is never inverted.
func ContentRect(dest image.Rectangle, base image.Image, middle image.Rectangle) image.Rectangle {
	if base == nil {
		return dest
	}
	return ComputeNineSlice(dest, base.Bounds(), middle).Content
}

// ComputeNineSlice calculates exact source and destination rectangles for all 9 slices
// (ordered row-major: TL, T, TR, L, Center, R, BL, B, BR) along with safe content bounds.
// When dest is smaller than the sum of opposite borders, border widths are clamped
// proportionally and Clamped is set to true without producing negative-sized slices.
func ComputeNineSlice(dest, baseBounds, middle image.Rectangle) NineSliceLayout {
	dest = dest.Canon()
	baseBounds = baseBounds.Canon()
	in := insetsFromBounds(baseBounds, middle)

	srcMidMinX := baseBounds.Min.X + in.Left
	srcMidMaxX := baseBounds.Max.X - in.Right
	srcMidMinY := baseBounds.Min.Y + in.Top
	srcMidMaxY := baseBounds.Max.Y - in.Bottom

	dstW := dest.Dx()
	dstH := dest.Dy()

	dstLeft, dstRight, clampedX := clampAxisBorders(in.Left, in.Right, dstW)
	dstTop, dstBottom, clampedY := clampAxisBorders(in.Top, in.Bottom, dstH)

	dstMidMinX := dest.Min.X + dstLeft
	dstMidMaxX := dest.Max.X - dstRight
	dstMidMinY := dest.Min.Y + dstTop
	dstMidMaxY := dest.Max.Y - dstBottom

	content := image.Rect(dstMidMinX, dstMidMinY, dstMidMaxX, dstMidMaxY)

	srcXs := [4]int{baseBounds.Min.X, srcMidMinX, srcMidMaxX, baseBounds.Max.X}
	srcYs := [4]int{baseBounds.Min.Y, srcMidMinY, srcMidMaxY, baseBounds.Max.Y}
	dstXs := [4]int{dest.Min.X, dstMidMinX, dstMidMaxX, dest.Max.X}
	dstYs := [4]int{dest.Min.Y, dstMidMinY, dstMidMaxY, dest.Max.Y}

	var parts [9]NineSlicePart
	idx := 0
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			parts[idx] = NineSlicePart{
				Src: image.Rect(srcXs[col], srcYs[row], srcXs[col+1], srcYs[row+1]),
				Dst: image.Rect(dstXs[col], dstYs[row], dstXs[col+1], dstYs[row+1]),
			}
			idx++
		}
	}

	return NineSliceLayout{
		Dest:       dest,
		Content:    content,
		BaseBounds: baseBounds,
		Middle:     middle,
		Insets:     in,
		MinWidth:   in.Horizontal(),
		MinHeight:  in.Vertical(),
		Clamped:    clampedX || clampedY,
		Parts:      parts,
	}
}

func clampAxisBorders(start, end, avail int) (int, int, bool) {
	if avail <= 0 {
		return 0, 0, start+end > 0
	}
	total := start + end
	if total <= avail {
		return start, end, false
	}
	// Proportionally shrink corners while ensuring clampedStart + clampedEnd == avail.
	clampedStart := (start * avail) / total
	clampedEnd := avail - clampedStart
	return clampedStart, clampedEnd, true
}

// Layout returns the computed NineSliceLayout for this frame.
func (f *Frame) Layout() NineSliceLayout {
	if f == nil || f.Base == nil {
		return NineSliceLayout{}
	}
	return ComputeNineSlice(f.Dest, f.Base.Bounds(), f.Middle)
}

// Insets returns the base image border insets around Section 5.
func (f *Frame) Insets() Insets {
	if f == nil || f.Base == nil {
		return Insets{}
	}
	return SafeInsets(f.Base, f.Middle)
}

// MinSize returns the minimum frame dimensions before borders collide.
func (f *Frame) MinSize() image.Point {
	if f == nil || f.Base == nil {
		return image.Point{}
	}
	return MinSize(f.Base, f.Middle)
}
