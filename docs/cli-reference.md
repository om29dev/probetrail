---
layout: default
title: CLI Reference — ProbeTrail
---

# CLI Reference

[← Back to Home](index.html)

```text
probetrail [command] [flags]
```

## Global Flags

| Flag | Description |
| :--- | :--- |
| `-h`, `--help` | Show help for `probetrail` or any subcommand |
| `-v`, `--version` | Print the ProbeTrail version |

---

## Commands

### `probetrail devices`

List all hardware devices discovered via `sysfs`.

```bash
probetrail devices [--json]
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--json` | `false` | Output discovered devices as formatted JSON |

**Example:**

```bash
probetrail devices
probetrail devices --json
```

---

### `probetrail inspect <device>`

Display detailed `sysfs` and driver information for a single device in JSON format.

```bash
probetrail inspect <device>
```

**Arguments:**
- `<device>` *(required)* — Device ID or path (as shown by `probetrail devices`).

**Example:**

```bash
probetrail inspect 1-1
```

---

### `probetrail trace [device]`

Reconstruct a device's 8-stage initialization lifecycle, or monitor live kernel `netlink` events in real time.

```bash
probetrail trace <device>
probetrail trace --follow
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--follow` | `false` | Monitor live kernel hardware events (`Ctrl+C` to stop) |

**Examples:**

```bash
# Reconstruct lifecycle for a specific device
probetrail trace 1-1

# Stream live uevent / udev events
probetrail trace --follow
```

---

### `probetrail explain <device>`

Generate an evidence-based failure explanation for a device, distinguishing confirmed failures, likely causes, and missing evidence.

```bash
probetrail explain <device>
```

**Arguments:**
- `<device>` *(required)* — Device ID to analyze.

**Example:**

```bash
probetrail explain 1-1
```

---

### `probetrail history <device>`

Show previously recorded events for a device from the SQLite history database (up to the 50 most recent events).

```bash
probetrail history <device> [--db <path>]
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--db` | `probetrail.db` | Path to the SQLite history database |

**Example:**

```bash
probetrail history 1-1
probetrail history 1-1 --db /var/lib/probetrail/history.db
```

---

### `probetrail compare <device>`

Compare the current state of a device (`Driver`, `DevNode`) against the latest saved snapshot in the SQLite database, then save the current state as a new snapshot.

```bash
probetrail compare <device> [--db <path>]
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--db` | `probetrail.db` | Path to the SQLite history database |

**Example:**

```bash
probetrail compare 1-1
```

---

### `probetrail report <device>`

Generate a diagnostic report for a device in one of several supported formats.

```bash
probetrail report <device> [--format <format>]
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--format` | `md` | Output format: `json`, `md`, `html`, or `dot` |

**Examples:**

```bash
# Markdown report (default)
probetrail report 1-1

# JSON report
probetrail report 1-1 --format json

# Standalone HTML report
probetrail report 1-1 --format html > report.html

# Graphviz DOT graph
probetrail report 1-1 --format dot > lifecycle.dot
```

---

### `probetrail tui`

Launch the interactive Bubble Tea terminal UI to browse discovered devices and inspect their details.

```bash
probetrail tui
```
