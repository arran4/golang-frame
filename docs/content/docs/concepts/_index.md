---
title: "Concepts & Architecture"
weight: 40
---

# Concepts & Architecture

```mermaid
flowchart LR
    Base["Base image.Image + Middle Rect"] --> Geom["ComputeNineSlice / SafeInsets"]
    Dest["Destination Rect"] --> Geom
    Geom --> Parts["9 NineSlicePart Rects (TL..BR) + Safe Content"]
    Parts --> Raster["Frame.At (image.Image / draw.Draw)"]
    Parts --> GPU["External Renderer (Ebiten / SVG / PDF)"]
```

- **Corners (1, 3, 7, 9)** keep 1:1 pixel proportions until destination size drops below `MinSize`, where they clamp proportionally.
- **Edges (2, 4, 6, 8) and Center (5)** either repeat (`frame.Repeating`, default) or scale (`frame.Stretched`).
- **Non-zero coordinate origins** on both `Dest` and `Base.Bounds()` are preserved across `ComputeNineSlice`, `Frame.At`, and `Section5` overrides.
