---
layout: default
title: Plugins & Go API
---

# Plugins & Go API

[← Back to Wiki Home](index.html)

## Hardware-Class Plugins

ProbeTrail includes built-in hardware-class plugins under `plugins/`:

- `plugins/usb` — USB device diagnostics
- `plugins/pci` — PCI device diagnostics
- `plugins/network` — Network interface diagnostics
- `plugins/storage` — Block & storage device diagnostics

## Public Go Package

The public API is exposed under `github.com/om29dev/probetrail/pkg/api`:

```go
import "github.com/om29dev/probetrail/pkg/api"
```

See [pkg.go.dev/github.com/om29dev/probetrail](https://pkg.go.dev/github.com/om29dev/probetrail) for full Go package documentation.
