package pci

import "github.com/om29dev/probetrail/pkg/api"

// Plugin provides PCI/PCIe-specific driver binding and initialization diagnostics.
type Plugin struct{}

func (Plugin) Name() string { return "pci" }

func (Plugin) Supports(dev api.Device) bool { return dev.Subsystem == "pci" }

func (Plugin) Diagnose(dev api.Device) []api.EvidenceItem {
	if dev.Driver == "" {
		return []api.EvidenceItem{{
			Confidence:  api.ConfidenceLikely,
			Stage:       api.StageDriverMatching,
			Description: "PCI device has no bound kernel driver",
			Source:      "plugin:pci",
		}}
	}
	return []api.EvidenceItem{{
		Confidence:  api.ConfidenceConfirmed,
		Stage:       api.StageDriverInitialization,
		Description: "PCI driver bound: " + dev.Driver,
		Source:      "plugin:pci",
	}}
}
