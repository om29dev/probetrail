---
layout: default
title: CLI Reference
---

# CLI Reference

[← Back to Wiki Home](index.html)

ProbeTrail provides a Cobra-based CLI (`cmd/probetrail`).

## Commands

| Command | Description |
| --- | --- |
| `probetrail devices` | List discovered hardware devices from `sysfs` |
| `probetrail trace --follow` | Monitor live kernel netlink `uevent` and `udev` events |
| `probetrail explain <device>` | Reconstruct device lifecycle and output evidence-based diagnosis |
| `probetrail history` | Query SQLite-backed device event history |
| `probetrail compare` | Compare device state snapshots over time |

## Output Formats

ProbeTrail supports multiple reporting formats depending on the command:

- **Interactive TUI** (Bubble Tea)
- **JSON**
- **Markdown**
- **HTML**
- **Graphviz DOT**
