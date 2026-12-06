---
title: "Integration"
weight: 50
---

# Integration with Sibling Libraries

`golang-frame` stays dependency-free above standard-library `image` + `golang.org/x/image` while integrating cleanly across rendering backends.

## With `golang-rpg-textbox`

`golang-rpg-textbox` uses `golang-frame` nine-slice assets and `Frame.MiddleRect()` to size dialog boxes cleanly around wrapped text, avatars, and name tags:

```go
layout := frame.ComputeNineSlice(dialogRect, themeFrame.Bounds(), themeCenter)
textBounds := layout.Content
```

## With Hardware / GPU Sub-Image Renderers (e.g. Ebiten)

Instead of calling `Frame.At(x, y)` per pixel on CPU, GPU UIs (`cards`, `metallic-coronal`) compute all 9 slice rectangles once via `frame.ComputeNineSlice` and draw scaled/tiled sub-images:

```go
layout := frame.ComputeNineSlice(destRect, baseImg.Bounds(), middleRect)
for _, part := range layout.Parts {
	if part.Src.Empty() || part.Dst.Empty() {
		continue
	}
	// Draw baseImg.SubImage(part.Src) into part.Dst (1:1 if sizes match, otherwise scaled)
}
```

## With Procedural Textures (`go-pattern`)

Plug any generated `image.Image` texture into Section 5 via `&frame.Section5{Image: patternImg, Replace: false}` and pick `Section5Zeroed`, `Zerod`, or `PassThrough` alignment.

See [`example/nineslice/main.go`](https://github.com/arran4/golang-frame/blob/main/example/nineslice/main.go) for a complete runnable program.
