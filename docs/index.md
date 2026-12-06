---
layout: default
title: ProbeTrail — Linux Hardware Lifecycle & Diagnostics
---

# ProbeTrail

**Linux Hardware Lifecycle & Diagnostics Platform**  
*Trace every device. Find every failure.*

ProbeTrail is an open-source Linux hardware diagnostics and lifecycle tracing tool written in Go. It discovers hardware via `sysfs`, reconstructs its 8-stage initialization lifecycle, monitors live kernel events, identifies failure points, and generates evidence-based explanations.

---

## Documentation

| Guide | Description |
| :--- | :--- |
| [Getting Started](getting-started.html) | Installation, uninstallation, prerequisites, and your first 5 minutes |
| [CLI Reference](cli-reference.html) | Complete reference for every command, flag, and output format |
| [Examples & Workflows](examples.html) | Real-world debugging, Graphviz diagrams, JSON scripting, and TUI usage |
| [Architecture & Lifecycle](architecture.html) | How ProbeTrail discovers, correlates, and diagnoses devices |
| [Plugins & Go API](plugins-and-api.html) | Hardware-class plugins and `pkg/api` usage |
| [Security Policy](security.html) | Reporting vulnerabilities and supported versions |

---

## Key Features

- **Hardware Discovery**: Discovers USB, PCI, network, storage, and serial devices via `sysfs`.
- **Live Event Monitoring**: Real-time kernel netlink `uevent` monitoring (`probetrail trace --follow`).
- **8-Stage Lifecycle Reconstruction**: Maps every device from hardware detection to userspace accessibility.
- **Evidence-Based Diagnosis**: Distinguishes confirmed failures, likely causes, and missing evidence (`probetrail explain <device>`).
- **History & State Comparison**: SQLite-backed event history and state snapshots (`probetrail history`, `probetrail compare`).
- **Multi-Format Reporting & TUI**: Export to JSON, Markdown, HTML, Graphviz DOT, or explore interactively with the Bubble Tea TUI.

---

## Quick Install

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/install.sh | bash
```

To install for the current user only (`~/.local/bin`, no `sudo` required):

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/install.sh | bash -s -- --user
```

To uninstall:

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/uninstall.sh | bash
```

See [Getting Started](getting-started.html) for source builds, Nix shell, and custom prefixes.

---

## Quick Start

```bash
# List all discovered hardware devices
probetrail devices

# Inspect a specific device in JSON
probetrail inspect <device>

# Reconstruct a device's 8-stage lifecycle
probetrail trace <device>

# Explain why a device failed or what evidence is missing
probetrail explain <device>

# Monitor live kernel hardware events
probetrail trace --follow

# Launch the interactive terminal UI
probetrail tui
```
