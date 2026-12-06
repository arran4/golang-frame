---
title: "Tutorials"
weight: 20
---

# Tutorials

## 1. Inspect Safe Content Areas Before Rendering

Query border thicknesses and safe content rectangles without allocating pixel buffers:

```go
insets := frame.SafeInsets(baseImg, middleRect)
minSz := frame.MinSize(baseImg, middleRect)
safeArea := frame.ContentRect(targetRect, baseImg, middleRect)
_ = insets
_ = minSz
_ = safeArea
```

Preset definitions in `frames` expose convenience methods directly:

```go
def := frames.Win95Window
safeArea := def.ContentRect(targetRect)
insets := def.Insets()
minSize := def.MinSize()
```

## 2. Handle Compact / Clamped Destination Sizes Safely

When a target rectangle is smaller than the frame's borders (`MinSize`), `frame.ComputeNineSlice` shrinks opposite borders proportionally so `Content` is never inverted (`Clamped == true`, `Content.Empty() == true` when zero middle remains).

## 3. Replace Section 5 with Custom Content or Textures

```go
fr := frame.NewFrame(
	dst.Bounds(),
	baseImg,
	middleRect,
	frame.Tiled,
	frame.Zerod,
	&frame.Section5{Image: contentImg, Replace: false},
)
draw.Draw(dst, dst.Bounds(), fr, dst.Bounds().Min, draw.Over)
```

Run `go run ./example/nineslice` to exercise both standard and compact clamped layouts.
