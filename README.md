# ProbeTrail

**Linux Hardware Lifecycle & Diagnostics Platform**  
*Trace every device. Find every failure.*

ProbeTrail is an open-source Linux hardware diagnostics and lifecycle tracing tool written in Go. It discovers hardware, reconstructs its 8-stage initialization lifecycle, monitors device events, identifies failure points, and generates evidence-based explanations.

## Features

- **Hardware Discovery**: Discovers USB, PCI, network, storage, and serial devices via `sysfs`.
- **Live Event Monitoring**: Real-time kernel netlink uevent and udev monitoring (`probetrail trace --follow`).
- **Lifecycle Reconstruction**: Reconstructs the 8-stage device journey from hardware discovery to userspace accessibility.
- **Evidence-Based Diagnosis**: Distinguishes confirmed failures, likely causes, and missing evidence (`probetrail explain <device>`).
- **History & Comparison**: SQLite-backed event history and state snapshots (`probetrail history`, `probetrail compare`).
- **Extensible Plugins & Reporting**: Hardware-class plugins (USB, PCI, Network, Storage) and JSON, Markdown, HTML, Graphviz DOT, and Bubble Tea TUI outputs.

## Installation

### Install Script (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/install.sh | bash
```

Install for the current user only (`~/.local/bin`, no `sudo` required):

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/install.sh | bash -s -- --user
```

### Uninstall

```bash
curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/uninstall.sh | bash
# Or from a local clone: ./install.sh --uninstall
```

## Quick Start

```bash
# List discovered devices
probetrail devices

# Follow live kernel uevent / udev events
probetrail trace --follow

# Explain a specific device's lifecycle and any failures
probetrail explain <device>

# Launch interactive terminal UI
probetrail tui
```

## Documentation

Full documentation, CLI reference, and examples are available at [om29dev.github.io/probetrail](https://om29dev.github.io/probetrail/).

## License

MIT License - see [LICENSE](LICENSE) for details.
