---
title: "Contributing & Troubleshooting"
weight: 60
---

# Contributing & Troubleshooting

## Local Verification

```sh
go test -race ./...
go vet ./...
git submodule update --init --recursive
hugo --source docs --minify
python3 docs/scripts/verify-site.py
```

## Generated Files

- `readme.md` and `images/gallery_*.png` are generated from `readme.md.tmpl` via `go run ./cmd/frames gallery`. Never hand-edit `readme.md`.
- `cmd/frames/` is generated via `go generate ./...` using `arran4/go-subcommand`.
