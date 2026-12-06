---
title: "Getting Started"
weight: 10
---

# Getting Started

## Installation

Requires **Go 1.26+**:

```sh
go get github.com/arran4/golang-frame@latest
```

## Minimal Example

```go
dst := image.NewRGBA(image.Rect(0, 0, 320, 180))
fr := frame.NewFrame(dst.Bounds(), frames.Win95Window.Image, frames.Win95Window.Middle, frame.Stretched)
draw.Draw(dst, dst.Bounds(), fr, dst.Bounds().Min, draw.Over)
interior := fr.MiddleRect()
```

See the runnable samples in [`example/`](https://github.com/arran4/golang-frame/tree/main/example).
