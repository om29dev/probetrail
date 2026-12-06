package diagnosis

import (
	"fmt"

	"github.com/om29dev/probetrail/pkg/api"
)

// Analyze evaluates a LifecycleTrace and produces an evidence-based DiagnosisReport.
// It distinguishes confirmed failures, likely causes, and missing evidence.
func Analyze(trace api.LifecycleTrace) api.DiagnosisReport {
	report := api.DiagnosisReport{
		Device: trace.Device,
	}

	if trace.Complete && trace.FailedStage == "" {
		report.ObservedProblem = "No initialization failure detected."
		for _, n := range trace.Nodes {
			if n.Status == api.StatusUnknown {
				report.Evidence = append(report.Evidence, api.EvidenceItem{
					Confidence:  api.ConfidenceMissing,
					Stage:       n.Stage,
					Description: fmt.Sprintf("No events observed for stage %s", n.Stage),
					Source:      "lifecycle",
				})
			}
		}
		return report
	}

	report.LikelyStage = trace.FailedStage
	report.ObservedProblem = fmt.Sprintf("Device initialization failed at stage %s.", trace.FailedStage)

	for _, n := range trace.Nodes {
		switch n.Status {
		case api.StatusFailed:
			report.Evidence = append(report.Evidence, api.EvidenceItem{
				Confidence:  api.ConfidenceConfirmed,
				Stage:       n.Stage,
				Description: n.Error,
				Source:      n.Source,
			})
		case api.StatusUnknown:
			report.Evidence = append(report.Evidence, api.EvidenceItem{
				Confidence:  api.ConfidenceMissing,
				Stage:       n.Stage,
				Description: fmt.Sprintf("Missing evidence for stage %s", n.Stage),
				Source:      "lifecycle",
			})
		}
	}

	switch trace.FailedStage {
	case api.StageDriverMatching:
		report.SuggestedSteps = []string{
			"Verify kernel module availability with modprobe.",
			"Check device vendor/product IDs against driver modalias tables.",
		}
	case api.StageDriverInitialization:
		report.SuggestedSteps = []string{
			"Inspect kernel messages (dmesg) for driver probe errors.",
			"Verify driver compatibility and kernel version.",
			"Check whether the device requires additional firmware.",
		}
	case api.StageFirmwareLoading:
		report.SuggestedSteps = []string{
			"Check /lib/firmware for missing firmware blobs.",
			"Inspect dmesg for request_firmware errors.",
		}
	case api.StageUdevProcessing:
		report.SuggestedSteps = []string{
			"Run udevadm test on the device sysfs path.",
			"Check /etc/udev/rules.d for failing or conflicting rules.",
		}
	default:
		report.SuggestedSteps = []string{
			"Inspect kernel logs (dmesg) and udevadm info for this device.",
		}
	}

	return report
}
