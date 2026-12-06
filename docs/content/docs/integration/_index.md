---
title: "Integration"
weight: 50
---

# Integration with Sibling Libraries

- **`golang-rpg-textbox`** uses `golang-frame` for dialog window borders and pairs `ContentRect` with `golang-wordwrap` text layout.
- **`go-pattern`** provides procedural `image.Image` textures that plug directly into `frame.Section5` or `frame.NewFrame`.
- **UI frameworks (e.g. Ebiten)** consume `ComputeNineSlice` parts for zero-allocation GPU sub-image drawing without adding framework dependencies to `golang-frame`.
