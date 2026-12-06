package api

import "time"

// LifecycleStage represents one of the 8 stages in a Linux device's lifecycle.
type LifecycleStage string

const (
	StageHardwareDiscovery        LifecycleStage = "hardware_discovery"
	StageKernelDetection          LifecycleStage = "kernel_detection"
	StageDriverMatching           LifecycleStage = "driver_matching"
	StageDriverInitialization     LifecycleStage = "driver_initialization"
	StageFirmwareLoading          LifecycleStage = "firmware_loading"
	StageDeviceRegistration       LifecycleStage = "device_registration"
	StageUdevProcessing           LifecycleStage = "udev_processing"
	StageApplicationAccessibility LifecycleStage = "application_accessibility"
)

// AllStages returns the 8 lifecycle stages in canonical order.
func AllStages() []LifecycleStage {
	return []LifecycleStage{
		StageHardwareDiscovery,
		StageKernelDetection,
		StageDriverMatching,
		StageDriverInitialization,
		StageFirmwareLoading,
		StageDeviceRegistration,
		StageUdevProcessing,
		StageApplicationAccessibility,
	}
}

// StageStatus represents the outcome of a lifecycle stage.
type StageStatus string

const (
	StatusPending StageStatus = "pending"
	StatusPassed  StageStatus = "passed"
	StatusFailed  StageStatus = "failed"
	StatusSkipped StageStatus = "skipped"
	StatusUnknown StageStatus = "unknown"
)

// Device represents a discovered Linux hardware device.
type Device struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Subsystem  string            `json:"subsystem"`
	Bus        string            `json:"bus,omitempty"`
	VendorID   string            `json:"vendor_id,omitempty"`
	ProductID  string            `json:"product_id,omitempty"`
	Class      string            `json:"class,omitempty"`
	Driver     string            `json:"driver,omitempty"`
	SysfsPath  string            `json:"sysfs_path"`
	DevNode    string            `json:"dev_node,omitempty"`
	ParentID   string            `json:"parent_id,omitempty"`
	Children   []string          `json:"children,omitempty"`
	Properties map[string]string `json:"properties,omitempty"`
}

// DeviceEvent represents a normalized event from netlink, udev, sysfs, or systemd.
type DeviceEvent struct {
	ID        string            `json:"id"`
	Timestamp time.Time         `json:"timestamp"`
	DeviceID  string            `json:"device_id"`
	SysfsPath string            `json:"sysfs_path,omitempty"`
	Subsystem string            `json:"subsystem,omitempty"`
	Action    string            `json:"action"`
	Source    string            `json:"source"`
	Stage     LifecycleStage    `json:"stage,omitempty"`
	Message   string            `json:"message"`
	Error     string            `json:"error,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// LifecycleNode represents a single stage in a reconstructed device lifecycle.
type LifecycleNode struct {
	Stage     LifecycleStage `json:"stage"`
	Status    StageStatus    `json:"status"`
	Timestamp *time.Time     `json:"timestamp,omitempty"`
	Source    string         `json:"source,omitempty"`
	Evidence  []string       `json:"evidence,omitempty"`
	Error     string         `json:"error,omitempty"`
}

// LifecycleTrace holds the reconstructed lifecycle for a device.
type LifecycleTrace struct {
	Device      Device          `json:"device"`
	Nodes       []LifecycleNode `json:"nodes"`
	StartTime   *time.Time      `json:"start_time,omitempty"`
	EndTime     *time.Time      `json:"end_time,omitempty"`
	Complete    bool            `json:"complete"`
	FailedStage LifecycleStage  `json:"failed_stage,omitempty"`
}

// EvidenceConfidence distinguishes confirmed failures from likely causes and missing evidence.
type EvidenceConfidence string

const (
	ConfidenceConfirmed EvidenceConfidence = "confirmed"
	ConfidenceLikely    EvidenceConfidence = "likely"
	ConfidenceMissing   EvidenceConfidence = "missing"
)

// EvidenceItem represents a single piece of diagnostic evidence.
type EvidenceItem struct {
	Confidence  EvidenceConfidence `json:"confidence"`
	Stage       LifecycleStage     `json:"stage"`
	Description string             `json:"description"`
	Source      string             `json:"source,omitempty"`
}

// DiagnosisReport represents an evidence-based failure explanation for a device.
type DiagnosisReport struct {
	Device          Device         `json:"device"`
	ObservedProblem string         `json:"observed_problem"`
	LikelyStage     LifecycleStage `json:"likely_stage,omitempty"`
	Evidence        []EvidenceItem `json:"evidence"`
	SuggestedSteps  []string       `json:"suggested_steps"`
}
