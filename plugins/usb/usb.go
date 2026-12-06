package usb

import "github.com/om29dev/probetrail/pkg/api"

// Plugin provides USB-specific enumeration and driver diagnostics.
type Plugin struct{}

func (Plugin) Name() string { return "usb" }

func (Plugin) Supports(dev api.Device) bool { return dev.Subsystem == "usb" }

func (Plugin) Diagnose(dev api.Device) []api.EvidenceItem {
	var out []api.EvidenceItem
	if dev.VendorID != "" && dev.ProductID != "" {
		out = append(out, api.EvidenceItem{
			Confidence:  api.ConfidenceConfirmed,
			Stage:       api.StageHardwareDiscovery,
			Description: "USB enumeration succeeded (" + dev.VendorID + ":" + dev.ProductID + ")",
			Source:      "plugin:usb",
		})
	}
	if dev.Driver == "" {
		out = append(out, api.EvidenceItem{
			Confidence:  api.ConfidenceLikely,
			Stage:       api.StageDriverMatching,
			Description: "No kernel driver currently bound to USB device",
			Source:      "plugin:usb",
		})
	}
	return out
}
