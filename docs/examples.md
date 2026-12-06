---
layout: default
title: Examples & Workflows — ProbeTrail
---

# Examples & Workflows

[← Back to Home](index.html)

Common real-world workflows for debugging Linux hardware with ProbeTrail.

---

## 1. Debug a Device That Isn't Working

Start by listing devices to find the target device ID, then trace its lifecycle and run `explain`:

```bash
# 1. Find the device ID
probetrail devices

# 2. Check where it stopped in the 8-stage lifecycle
probetrail trace 1-1

# 3. Get an evidence-based diagnosis
probetrail explain 1-1
```

---

## 2. Watch Live Hotplug Events

Plug in or unplug a USB device, network adapter, or storage drive while streaming kernel events:

```bash
probetrail trace --follow
```

Press `Ctrl+C` to stop monitoring.

---

## 3. Generate a Visual Lifecycle Diagram (Graphviz)

Export a device's lifecycle as a Graphviz DOT graph and render it to SVG or PNG:

```bash
probetrail report 1-1 --format dot | dot -Tsvg > lifecycle.svg
```

---

## 4. Export an HTML Diagnostic Report

Share a self-contained HTML report with teammates or attach it to a bug report:

```bash
probetrail report 1-1 --format html > device-report.html
```

---

## 5. Track Driver & Device Node Changes Over Time

Use `compare` before and after a kernel update, driver reload, or udev rule change:

```bash
# Save initial baseline snapshot
probetrail compare 1-1

# ... reload driver or change udev rules ...

# Compare current state against the saved snapshot
probetrail compare 1-1
```

View past recorded events with:

```bash
probetrail history 1-1
```

---

## 6. Script with JSON Output

Combine `probetrail devices --json` with `jq` to filter devices by subsystem or missing driver:

```bash
# List all USB devices
probetrail devices --json | jq '.[] | select(.Subsystem == "usb")'

# Find devices without a bound driver
probetrail devices --json | jq '.[] | select(.Driver == "") | {ID, Subsystem, SysfsPath}'
```

---

## 7. Interactive Exploration

Launch the terminal UI to browse all discovered devices interactively:

```bash
probetrail tui
```
