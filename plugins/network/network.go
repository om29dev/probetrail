package network

import "github.com/om29dev/probetrail/pkg/api"

// Plugin provides network interface diagnostics.
type Plugin struct{}

func (Plugin) Name() string { return "network" }

func (Plugin) Supports(dev api.Device) bool { return dev.Subsystem == "net" }

func (Plugin) Diagnose(dev api.Device) []api.EvidenceItem {
	return []api.EvidenceItem{{
		Confidence:  api.ConfidenceConfirmed,
		Stage:       api.StageDeviceRegistration,
		Description: "Network interface registered: " + dev.Name,
		Source:      "plugin:network",
	}}
}
