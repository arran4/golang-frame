---
title: "golang-frame"
type: docs
bookToc: false
---

# golang-frame

`golang-frame` provides nine-slice geometry calculation, safe content-inset inspection, and `image.Image` frame composition for Go.

- **Pure 9-slice geometry (`ComputeNineSlice`, `SafeInsets`, `MinSize`, `ContentRect`):** Reusable by CPU rasterizers, GPU renderers (such as Ebiten), and vector backends.
- **Built-in frame presets (`frames`):** Ready-to-use pixel-art and retro window borders with queryable border insets.
- **Custom & procedural backgrounds (`Section5`):** Overlay or replace the interior with any `image.Image` (including procedural `go-pattern` images).

## Start Here

- [Getting Started]({{< relref "/docs/getting-started" >}}) — install, Go version, and minimal example.
- [Tutorials]({{< relref "/docs/tutorials" >}}) — draw frames, inspect `ContentRect`, and embed `Section5` content.
- [Architecture & Geometry]({{< relref "/docs/concepts" >}}) — 9-slice regions, border clamping, and coordinate origins.
- [API Reference on pkg.go.dev](https://pkg.go.dev/github.com/arran4/golang-frame) — authoritative symbol-level GoDoc.
