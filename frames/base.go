package frames

import "image"

// Definition represents a generated frame asset, including its image and middle geometry.
type Definition struct {
	// Name is the unique identifier for this frame design and size.
	Name string
	// Middle defines the content area within the frame image that will be preserved or stretched.
	Middle image.Rectangle
	// Image contains the base pixel data for the frame border.
	Image image.Image
}

// Insets returns the left, top, right, and bottom border thicknesses (in pixels).
func (d *Definition) Insets() (left, top, right, bottom int) {
	if d == nil || d.Image == nil {
		return 0, 0, 0, 0
	}
	b := d.Image.Bounds()
	mid := d.Middle.Intersect(b)
	if mid.Empty() {
		return 0, 0, 0, 0
	}
	return mid.Min.X - b.Min.X, mid.Min.Y - b.Min.Y, b.Max.X - mid.Max.X, b.Max.Y - mid.Max.Y
}

// MinSize returns the minimum width and height required before frame borders collide.
func (d *Definition) MinSize() image.Point {
	l, t, r, b := d.Insets()
	return image.Pt(l+r, t+b)
}

// ContentRect returns the interior content rectangle inside dest, clamping borders
// proportionally if dest is smaller than MinSize.
func (d *Definition) ContentRect(dest image.Rectangle) image.Rectangle {
	dest = dest.Canon()
	l, t, r, b := d.Insets()
	if w := dest.Dx(); w < l+r && l+r > 0 {
		l = (l * w) / (l + r)
		r = w - l
	}
	if h := dest.Dy(); h < t+b && t+b > 0 {
		t = (t * h) / (t + b)
		b = h - t
	}
	return image.Rect(dest.Min.X+l, dest.Min.Y+t, dest.Max.X-r, dest.Max.Y-b)
}
