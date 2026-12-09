package frame_test

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	frame "github.com/arran4/golang-frame"
	"github.com/arran4/golang-frame/frames"
)

func TestComputeNineSlice_NonZeroOriginsAndClamping(t *testing.T) {
	base := image.Rect(10, 20, 50, 60)   // 40x40
	middle := image.Rect(18, 25, 40, 48) // left=8, top=5, right=10, bottom=12
	dest := image.Rect(100, 200, 180, 260)

	layout := frame.ComputeNineSlice(dest, base, middle)
	if layout.Clamped {
		t.Fatalf("expected Clamped=false for %v", dest)
	}
	if layout.Insets != (frame.Insets{Left: 8, Top: 5, Right: 10, Bottom: 12}) {
		t.Fatalf("unexpected insets: %+v", layout.Insets)
	}
	if layout.MinWidth != 18 || layout.MinHeight != 17 {
		t.Fatalf("unexpected min size: %dx%d", layout.MinWidth, layout.MinHeight)
	}
	if want := image.Rect(108, 205, 170, 248); layout.Content != want {
		t.Fatalf("Content = %v, want %v", layout.Content, want)
	}
	if layout.Parts[4].Src != middle {
		t.Fatalf("center Src = %v, want %v", layout.Parts[4].Src, middle)
	}
	if layout.Parts[4].Dst != layout.Content {
		t.Fatalf("center Dst = %v, want %v", layout.Parts[4].Dst, layout.Content)
	}
	for i, part := range layout.Parts {
		if part.Dst.Min.X > part.Dst.Max.X || part.Dst.Min.Y > part.Dst.Max.Y {
			t.Fatalf("part %d has inverted dst rect %v", i, part.Dst)
		}
	}

	// Compact clamping: dest smaller than min border dimensions
	compact := image.Rect(5, 5, 14, 13) // 9x8 < 18x17
	clayout := frame.ComputeNineSlice(compact, base, middle)
	if !clayout.Clamped {
		t.Fatalf("expected Clamped=true for compact dest %v", compact)
	}
	if !clayout.Content.Empty() {
		t.Fatalf("expected empty content on border-only compact rect, got %v", clayout.Content)
	}
	for i, part := range clayout.Parts {
		if part.Dst.Min.X > part.Dst.Max.X || part.Dst.Min.Y > part.Dst.Max.Y {
			t.Fatalf("compact part %d has inverted dst rect %v", i, part.Dst)
		}
	}
}

func TestFrame_CompactAndZeroMiddleSafety(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 24, 24))
	draw.Draw(base, base.Bounds(), image.NewUniform(color.RGBA{30, 60, 120, 255}), image.Point{}, draw.Src)

	// Compact destination smaller than corners (10x8 vs 16x16 borders)
	compactDest := image.Rect(10, 10, 20, 18)
	fr := frame.NewFrame(compactDest, base, image.Rect(8, 8, 16, 16), frame.Stretched)
	out := image.NewRGBA(compactDest)
	draw.Draw(out, compactDest, fr, compactDest.Min, draw.Src)
	if !fr.MiddleRect().Empty() {
		t.Fatalf("expected empty MiddleRect for compact frame, got %v", fr.MiddleRect())
	}

	// Zero-width/height middle rectangle must not divide by zero in Repeating mode
	zeroMid := image.Rect(12, 12, 12, 12)
	frZero := frame.NewFrame(image.Rect(0, 0, 40, 40), base, zeroMid)
	_ = frZero.At(15, 15)
}

func TestFrame_ProceduralSourceAndContactSheetDeterminism(t *testing.T) {
	// Verify procedural image.Image works cleanly as Section5 replacement over built-in frames.
	procPattern := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if (x/4+y/4)%2 == 0 {
				procPattern.Set(x, y, color.RGBA{20, 40, 80, 255})
			} else {
				procPattern.Set(x, y, color.RGBA{30, 55, 100, 255})
			}
		}
	}

	families := []*frames.Definition{
		frames.Win95Window,
		frames.WindowRetro,
		frames.SignWarning,
		frames.Wood,
	}
	sizes := []struct {
		name string
		rect image.Rectangle
	}{
		{"compact_16_9", image.Rect(0, 0, 160, 90)},
		{"expanded_16_9", image.Rect(0, 0, 480, 270)},
		{"compact_9_16", image.Rect(0, 0, 90, 160)},
		{"expanded_9_16", image.Rect(0, 0, 270, 480)},
	}

	renderSheet := func() []byte {
		const cellW, cellH = 500, 500
		sheet := image.NewRGBA(image.Rect(0, 0, len(families)*cellW, len(sizes)*cellH))
		for fi, def := range families {
			if def.MinSize().X <= 0 || def.MinSize().Y <= 0 {
				t.Fatalf("frame %s has non-positive MinSize %v", def.Name, def.MinSize())
			}
			for si, sz := range sizes {
				dstRect := sz.rect.Add(image.Pt(fi*cellW+10, si*cellH+10))
				fr := frame.NewFrame(dstRect, def.Image, def.Middle, frame.Stretched, &frame.Section5{
					Image:   procPattern,
					Replace: false,
				})
				draw.Draw(sheet, dstRect, fr, dstRect.Min, draw.Over)

				content := fr.MiddleRect()
				if !content.In(dstRect) {
					t.Fatalf("%s %s content %v outside dest %v", def.Name, sz.name, content, dstRect)
				}
				if def.ContentRect(dstRect) != content {
					t.Fatalf("%s %s def.ContentRect=%v != fr.MiddleRect=%v", def.Name, sz.name, def.ContentRect(dstRect), content)
				}
			}
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, sheet); err != nil {
			t.Fatalf("encode contact sheet: %v", err)
		}
		sum := sha256.Sum256(buf.Bytes())
		return sum[:]
	}

	hash1 := renderSheet()
	hash2 := renderSheet()
	if !bytes.Equal(hash1, hash2) {
		t.Fatalf("non-deterministic frame contact-sheet rendering")
	}
}

type customFrameOption func(*frame.Frame)

func (o customFrameOption) Option(f *frame.Frame) { o(f) }

func TestFrame_RenderAgreesWithComputeNineSlice(t *testing.T) {
	// 9 distinct opaque colors at a non-zero source origin (10,20)-(40,50)
	baseBounds := image.Rect(10, 20, 40, 50)
	middle := image.Rect(16, 25, 32, 42) // left=6, top=5, right=8, bottom=8
	base := image.NewRGBA(baseBounds)
	sliceColors := [9]color.RGBA{
		{200, 10, 10, 255}, {10, 200, 10, 255}, {10, 10, 200, 255},
		{200, 200, 10, 255}, {200, 10, 200, 255}, {10, 200, 200, 255},
		{120, 80, 40, 255}, {40, 120, 80, 255}, {80, 40, 120, 255},
	}

	initLayout := frame.ComputeNineSlice(baseBounds, baseBounds, middle)
	for i, part := range initLayout.Parts {
		for y := part.Src.Min.Y; y < part.Src.Max.Y; y++ {
			for x := part.Src.Min.X; x < part.Src.Max.X; x++ {
				base.SetRGBA(x, y, sliceColors[i])
			}
		}
	}

	overrideColor := color.RGBA{255, 255, 255, 255}
	s5Img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	draw.Draw(s5Img, s5Img.Bounds(), image.NewUniform(overrideColor), image.Point{}, draw.Src)

	for _, tc := range []struct {
		name string
		dest image.Rectangle
	}{
		{"normal_nonzero_origin", image.Rect(100, 200, 180, 260)},
		{"exact_min_borders", image.Rect(50, 60, 64, 73)},
		{"compact_clamped", image.Rect(5, 7, 13, 14)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			layout := frame.ComputeNineSlice(tc.dest, baseBounds, middle)
			fr := frame.NewFrame(tc.dest, base, middle, frame.Stretched, &frame.Section5{Image: s5Img, Replace: true})
			if fr.MiddleRect() != layout.Content {
				t.Fatalf("MiddleRect %v != layout.Content %v", fr.MiddleRect(), layout.Content)
			}
			for i, part := range layout.Parts {
				want := sliceColors[i]
				if i == 4 {
					want = overrideColor
				}
				for y := part.Dst.Min.Y; y < part.Dst.Max.Y; y++ {
					for x := part.Dst.Min.X; x < part.Dst.Max.X; x++ {
						got := color.RGBAModel.Convert(fr.At(x, y)).(color.RGBA)
						if got != want {
							t.Fatalf("part %d pixel (%d,%d) = %+v, want %+v", i, x, y, got, want)
						}
					}
				}
			}
		})
	}

	// Zero-area destination must not panic and must return transparent pixel.
	frZero := frame.NewFrame(image.Rect(10, 10, 10, 20), base, middle)
	if _, _, _, a := frZero.At(10, 10).RGBA(); a != 0 {
		t.Fatalf("expected transparent pixel on zero-area frame, got alpha=%d", a)
	}
}

func TestFrame_CustomOptionsAlphaModeAndZeroMiddleSafety(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 24, 24))
	draw.Draw(base, base.Bounds(), image.NewUniform(color.RGBA{10, 20, 30, 255}), image.Point{}, draw.Src)
	middle := image.Rect(8, 8, 16, 16)

	customCalled := false
	opt := customFrameOption(func(f *frame.Frame) {
		customCalled = true
		f.BorderMode = frame.Stretched
	})

	alphaCalled := false
	s5 := image.NewRGBA(image.Rect(0, 0, 30, 30))
	draw.Draw(s5, s5.Bounds(), image.NewUniform(color.NRGBA{200, 100, 50, 128}), image.Point{}, draw.Src)

	fr := frame.NewFrame(image.Rect(0, 0, 40, 40), base, middle, opt, &frame.Section5{
		Image: s5,
		AlphaMode: func(destC color.Color, a1, r1, g1, b1 uint32) color.Color {
			alphaCalled = true
			return color.RGBA{99, 88, 77, 255}
		},
	})
	if !customCalled || fr.BorderMode != frame.Stretched {
		t.Fatalf("custom frame.Options not applied")
	}
	got := color.RGBAModel.Convert(fr.At(20, 20)).(color.RGBA)
	if !alphaCalled || got != (color.RGBA{99, 88, 77, 255}) {
		t.Fatalf("custom Section5.AlphaMode not used cleanly: called=%v got=%+v", alphaCalled, got)
	}

	// Zero-width/zero-height middle must not divide by zero in ValidateSize or MeasureFrame.
	zeroMid := image.Rect(12, 12, 12, 12)
	frZeroMid := frame.NewFrame(image.Rect(0, 0, 24, 24), base, zeroMid)
	if err := frZeroMid.ValidateSize(24, 24); err != nil {
		t.Fatalf("ValidateSize(24,24) unexpected error: %v", err)
	}
	if err := frZeroMid.ValidateSize(30, 24); err == nil {
		t.Fatalf("expected error for mismatched width with zero-width middle")
	}
	wl, wh, hl, hh := frame.MeasureFrame(base, zeroMid, 30, 30)
	if wl != 24 || wh != 24 || hl != 24 || hh != 24 {
		t.Fatalf("MeasureFrame zero-middle = (%d,%d,%d,%d), want all 24", wl, wh, hl, hh)
	}
}
