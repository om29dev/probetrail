---
layout: default
title: Architecture & Lifecycle
---

# Architecture & 8-Stage Lifecycle

[← Back to Wiki Home](index.html)

## Pipeline Overview

ProbeTrail is structured into focused internal packages under `internal/`:

1. **`collector`**: Discovers hardware devices via Linux `sysfs` (USB, PCI, network, storage, serial).
2. **`events`**: Captures real-time kernel netlink `uevent` and `udev` events.
3. **`correlation`**: Correlates raw hardware events with discovered `sysfs` device nodes.
4. **`lifecycle`**: Reconstructs the 8-stage device initialization lifecycle from hardware discovery to userspace accessibility.
5. **`diagnosis`**: Evaluates lifecycle evidence to distinguish **confirmed failures**, **likely causes**, and **missing evidence** without inventing root causes.
6. **`storage`**: Persists event history and state snapshots in SQLite (`modernc.org/sqlite`).
7. **`reporting` & `tui`**: Renders diagnostics as JSON, Markdown, HTML, Graphviz DOT, or an interactive Bubble Tea TUI.

## 8-Stage Device Lifecycle

Each device's journey is traced across 8 stages:

1. Physical / Bus Discovery
2. Kernel Device Registration (`sysfs`)
3. Driver Matching & Binding
4. Firmware / Resource Allocation
5. Subsystem Initialization
6. Device Node Creation (`/dev`)
7. Udev Rule Processing
8. Userspace Accessibility
