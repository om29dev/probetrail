package lifecycle

import (
	"testing"
	"time"

	"github.com/om29dev/probetrail/pkg/api"
)

func TestReconstructFailedProbe(t *testing.T) {
	now := time.Now().UTC()
	dev := api.Device{
		ID:        "usb:1-1",
		Name:      "1-1",
		Subsystem: "usb",
		SysfsPath: "/sys/bus/usb/devices/1-1",
		Driver:    "cp210x",
	}
	events := []api.DeviceEvent{
		{Timestamp: now, DeviceID: dev.ID, Stage: api.StageKernelDetection, Source: "netlink", Message: "USB device detected"},
		{Timestamp: now.Add(time.Millisecond), DeviceID: dev.ID, Stage: api.StageDriverMatching, Source: "netlink", Message: "Matched driver cp210x"},
		{Timestamp: now.Add(2 * time.Millisecond), DeviceID: dev.ID, Stage: api.StageDriverInitialization, Source: "kernel", Message: "cp210x probe", Error: "probe failed with error -EIO"},
	}

	trace := Reconstruct(dev, events)
	if trace.Complete {
		t.Fatal("expected trace to be incomplete on probe failure")
	}
	if trace.FailedStage != api.StageDriverInitialization {
		t.Fatalf("expected failed stage %s, got %s", api.StageDriverInitialization, trace.FailedStage)
	}
	if len(trace.Nodes) != 8 {
		t.Fatalf("expected 8 stages, got %d", len(trace.Nodes))
	}
}
