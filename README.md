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

## Quick Start

```bash
# Enter reproducible Nix development shell
nix-shell

# Build ProbeTrail
go build -o probetrail ./cmd/probetrail

# List discovered devices
./probetrail devices
```

## License

MIT License - see [LICENSE](LICENSE) for details.
