package diagnosis

import (
	"testing"

	"github.com/om29dev/probetrail/pkg/api"
)

func TestAnalyzeDriverProbeFailure(t *testing.T) {
	trace := api.LifecycleTrace{
		Device:      api.Device{ID: "usb:1-1", Name: "1-1"},
		Complete:    false,
		FailedStage: api.StageDriverInitialization,
		Nodes: []api.LifecycleNode{
			{Stage: api.StageHardwareDiscovery, Status: api.StatusPassed, Source: "sysfs"},
			{Stage: api.StageDriverInitialization, Status: api.StatusFailed, Source: "kernel", Error: "probe failed (-EIO)"},
			{Stage: api.StageUdevProcessing, Status: api.StatusUnknown},
		},
	}

	rep := Analyze(trace)
	if rep.LikelyStage != api.StageDriverInitialization {
		t.Fatalf("expected likely stage %s, got %s", api.StageDriverInitialization, rep.LikelyStage)
	}
	if len(rep.Evidence) != 2 {
		t.Fatalf("expected 2 evidence items (1 confirmed, 1 missing), got %d", len(rep.Evidence))
	}
	if rep.Evidence[0].Confidence != api.ConfidenceConfirmed {
		t.Errorf("expected confirmed confidence, got %s", rep.Evidence[0].Confidence)
	}
	if rep.Evidence[1].Confidence != api.ConfidenceMissing {
		t.Errorf("expected missing confidence, got %s", rep.Evidence[1].Confidence)
	}
}
