package api

// Plugin defines the interface for hardware-class-specific diagnostic plugins.
type Plugin interface {
	Name() string
	Supports(dev Device) bool
	Diagnose(dev Device) []EvidenceItem
}
