package lifecycle

import (
	"os"
	"sort"

	"github.com/om29dev/probetrail/pkg/api"
)

// Reconstruct builds an 8-stage LifecycleTrace from a device and its correlated events.
func Reconstruct(dev api.Device, events []api.DeviceEvent) api.LifecycleTrace {
	sorted := make([]api.DeviceEvent, len(events))
	copy(sorted, events)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	byStage := make(map[api.LifecycleStage][]api.DeviceEvent)
	for _, ev := range sorted {
		if ev.Stage != "" {
			byStage[ev.Stage] = append(byStage[ev.Stage], ev)
		}
	}

	trace := api.LifecycleTrace{
		Device:   dev,
		Complete: true,
	}

	if len(sorted) > 0 {
		t0 := sorted[0].Timestamp
		t1 := sorted[len(sorted)-1].Timestamp
		trace.StartTime = &t0
		trace.EndTime = &t1
	}

	for _, stage := range api.AllStages() {
		node := api.LifecycleNode{
			Stage:  stage,
			Status: api.StatusUnknown,
		}

		if evs := byStage[stage]; len(evs) > 0 {
			ts := evs[len(evs)-1].Timestamp
			node.Timestamp = &ts
			node.Source = evs[0].Source
			node.Status = api.StatusPassed
			for _, ev := range evs {
				if ev.Message != "" {
					node.Evidence = append(node.Evidence, ev.Message)
				}
				if ev.Error != "" {
					node.Status = api.StatusFailed
					node.Error = ev.Error
					trace.Complete = false
					if trace.FailedStage == "" {
						trace.FailedStage = stage
					}
				}
			}
		} else {
			// Infer from sysfs/devnode state when events are absent
			switch stage {
			case api.StageHardwareDiscovery:
				if dev.SysfsPath != "" {
					node.Status = api.StatusPassed
					node.Source = "sysfs"
					node.Evidence = []string{"Device present in sysfs: " + dev.SysfsPath}
				}
			case api.StageDriverMatching:
				if dev.Driver != "" {
					node.Status = api.StatusPassed
					node.Source = "sysfs"
					node.Evidence = []string{"Driver bound: " + dev.Driver}
				}
			case api.StageFirmwareLoading:
				node.Status = api.StatusSkipped
				node.Evidence = []string{"No firmware request observed"}
			case api.StageApplicationAccessibility:
				if dev.DevNode != "" {
					if _, err := os.Stat(dev.DevNode); err == nil {
						node.Status = api.StatusPassed
						node.Source = "devfs"
						node.Evidence = []string{"Device node accessible: " + dev.DevNode}
					}
				}
			}
		}

		trace.Nodes = append(trace.Nodes, node)
	}

	return trace
}
