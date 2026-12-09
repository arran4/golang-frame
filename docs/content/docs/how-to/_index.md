---
title: "How-To Guides"
weight: 30
---

# How-To Guides

## GPU / Sub-Image Rendering with `ComputeNineSlice`

Backends like Ebiten can draw 9 hardware-accelerated sub-images instead of sampling `Frame.At` pixel-by-pixel:

```go
layout := frame.ComputeNineSlice(destRect, baseImg.Bounds(), middleRect)
for _, part := range layout.Parts {
    // Draw baseImg.SubImage(part.Src) scaled/tiled into part.Dst
    _ = part
}
```

## Compact Frames & Clamping

When `destRect` is narrower or shorter than the sum of opposite corner borders (`MinSize`), `ComputeNineSlice` sets `layout.Clamped = true` and shrinks opposite borders proportionally so `Content` is empty rather than inverted.
