---
layout: default
title: Getting Started — ProbeTrail
---

# Getting Started

[← Back to Home](index.html)

This guide covers installing ProbeTrail, verifying your environment, and running your first hardware diagnostics.

---

## Prerequisites

- **OS**: Linux (requires `/sys` (`sysfs`) and kernel `netlink` for live event monitoring)
- **Go**: Go 1.21+ (required when building from source or using `install.sh`), **or**
- **Nix**: `nix-shell` using the repository's `shell.nix`

---

## Installation

### Option 1: Install Script (Recommended)

Install system-wide to `/usr/local/bin/probetrail`:

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/install.sh | bash
```

Install for the current user only (`~/.local/bin/probetrail`, no `sudo` required):

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/install.sh | bash -s -- --user
```

Install to a custom prefix:

```bash
./install.sh --prefix /opt/probetrail
```

### Option 2: `go install`

```bash
go install github.com/om29dev/probetrail/cmd/probetrail@latest
```

### Option 3: Build from Source

```bash
git clone https://github.com/om29dev/probetrail.git
cd probetrail
go build -o probetrail ./cmd/probetrail
```

### Option 4: Nix Development Shell

```bash
git clone https://github.com/om29dev/probetrail.git
cd probetrail
nix-shell
go build -o probetrail ./cmd/probetrail
```

---

## Uninstallation

If you installed ProbeTrail using `install.sh`:

```bash
# Using uninstall.sh
./uninstall.sh

# Or via install.sh
./install.sh --uninstall

# Or remotely
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/uninstall.sh | bash
```

---

## Verify Installation

```bash
probetrail --version
probetrail --help
```

---

## First Steps

1. **Discover your hardware**:
   ```bash
   probetrail devices
   ```
   This prints a table of detected devices with their `ID`, `SUBSYSTEM`, `VENDOR:PRODUCT`, `DRIVER`, and `DEVNODE`.

2. **Inspect a device**:
   Pick any device ID from `probetrail devices` and inspect its full `sysfs` attributes:
   ```bash
   probetrail inspect <device>
   ```

3. **Trace its lifecycle**:
   ```bash
   probetrail trace <device>
   ```

4. **Diagnose issues**:
   ```bash
   probetrail explain <device>
   ```

5. **Explore interactively**:
   ```bash
   probetrail tui
   ```

---

## Next Steps

- Read the [CLI Reference](cli-reference.html) for all commands and flags.
- Browse [Examples & Workflows](examples.html) for real-world usage patterns.
