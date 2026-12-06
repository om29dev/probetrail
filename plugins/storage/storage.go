package storage

import "github.com/om29dev/probetrail/pkg/api"

// Plugin provides block storage device diagnostics.
type Plugin struct{}

func (Plugin) Name() string { return "storage" }

func (Plugin) Supports(dev api.Device) bool { return dev.Subsystem == "block" }

func (Plugin) Diagnose(dev api.Device) []api.EvidenceItem {
	if dev.DevNode == "" {
		return []api.EvidenceItem{{
			Confidence:  api.ConfidenceLikely,
			Stage:       api.StageUdevProcessing,
			Description: "Block device missing /dev node",
			Source:      "plugin:storage",
		}}
	}
	return []api.EvidenceItem{{
		Confidence:  api.ConfidenceConfirmed,
		Stage:       api.StageApplicationAccessibility,
		Description: "Block device node present: " + dev.DevNode,
		Source:      "plugin:storage",
	}}
}
