---
layout: default
title: ProbeTrail Wiki
---

# ProbeTrail Wiki

**Linux Hardware Lifecycle & Diagnostics Platform**  
*Trace every device. Find every failure.*

ProbeTrail is an open-source Linux hardware diagnostics and lifecycle tracing tool written in Go. It discovers hardware via `sysfs`, reconstructs its 8-stage initialization lifecycle, monitors live kernel events, identifies failure points, and generates evidence-based explanations.

## Documentation

- [Architecture & Lifecycle](architecture.html) — How ProbeTrail discovers, correlates, and diagnoses devices.
- [CLI Reference](cli-reference.html) — Commands, flags, and output formats.
- [Plugins & Go API](plugins-and-api.html) — Hardware-class plugins and `pkg/api` usage.
- [Security Policy](security.html) — Reporting vulnerabilities and supported versions.

## Installation

### Install via Go

```bash
go install github.com/om29dev/probetrail/cmd/probetrail@latest
```

### Build from Source

```bash
git clone https://github.com/om29dev/probetrail.git
cd probetrail
go build -o probetrail ./cmd/probetrail
```

### Nix Development Shell

```bash
nix-shell
go build -o probetrail ./cmd/probetrail
```

## Quick Start

```bash
# List discovered devices
./probetrail devices

# Follow live kernel uevent / udev events
./probetrail trace --follow

# Explain a specific device's lifecycle and any failures
./probetrail explain <device>

# View historical device events and compare snapshots
./probetrail history
./probetrail compare
```
