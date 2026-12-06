---
title: "Tutorials"
weight: 20
---

# Tutorials

## Inspecting Safe Content Areas Before Rendering

Query border thicknesses and safe content rects without allocating pixels:

```go
insets := frame.SafeInsets(baseImg, middleRect)
minSz := frame.MinSize(baseImg, middleRect)
safeArea := frame.ContentRect(targetRect, baseImg, middleRect)
```

For preset definitions in `frames`:

```go
def := frames.WindowRetro
safeArea := def.ContentRect(targetRect)
```

## Replacing Section 5 with a Procedural `image.Image`

Pass any `image.Image` (such as a `go-pattern` generator) via `&frame.Section5{Image: patternImg, Replace: false}` and choose alignment with `frame.Section5Zeroed`, `frame.Zerod`, or `frame.PassThrough`.
