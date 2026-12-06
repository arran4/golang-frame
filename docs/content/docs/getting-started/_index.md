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
package main

import (
	"fmt"
	"image"
	"image/draw"

	frame "github.com/arran4/golang-frame"
	"github.com/arran4/golang-frame/frames"
)

func main() {
	dst := image.NewRGBA(image.Rect(0, 0, 320, 180))
	fr := frame.NewFrame(dst.Bounds(), frames.Win95Window.Image, frames.Win95Window.Middle, frame.Stretched)
	draw.Draw(dst, dst.Bounds(), fr, dst.Bounds().Min, draw.Over)
	fmt.Printf("Safe content interior: %v\n", fr.MiddleRect())
}
```

See the runnable examples under [`example/`](https://github.com/arran4/golang-frame/tree/main/example), including [`example/nineslice/main.go`](https://github.com/arran4/golang-frame/blob/main/example/nineslice/main.go) for geometry-only nine-slice computation.
