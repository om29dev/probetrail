package reporting

import (
	"strings"
	"testing"

	"github.com/om29dev/probetrail/pkg/api"
)

func TestFormatOutputs(t *testing.T) {
	trace := api.LifecycleTrace{
		Device: api.Device{ID: "usb:1-1"},
		Nodes: []api.LifecycleNode{
			{Stage: api.StageHardwareDiscovery, Status: api.StatusPassed},
			{Stage: api.StageKernelDetection, Status: api.StatusPassed},
		},
	}
	rep := api.DiagnosisReport{
		Device:          trace.Device,
		ObservedProblem: "No failure",
	}

	for _, fm := range []string{"json", "md", "html", "dot"} {
		out, err := Format(trace, rep, fm)
		if err != nil {
			t.Fatalf("Format(%s) failed: %v", fm, err)
		}
		if !strings.Contains(out, "usb:1-1") && fm != "dot" {
			t.Errorf("Format(%s) missing device ID", fm)
		}
	}
}
