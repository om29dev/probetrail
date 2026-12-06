package correlation

import (
	"strings"

	"github.com/om29dev/probetrail/pkg/api"
)

// Correlate filters events that belong to the given device by ID, sysfs path, or devnode.
func Correlate(dev api.Device, events []api.DeviceEvent) []api.DeviceEvent {
	var matched []api.DeviceEvent
	for _, ev := range events {
		if matchesDevice(dev, ev) {
			matched = append(matched, ev)
		}
	}
	return matched
}

func matchesDevice(dev api.Device, ev api.DeviceEvent) bool {
	if ev.DeviceID != "" && ev.DeviceID == dev.ID {
		return true
	}
	if dev.SysfsPath != "" && ev.SysfsPath != "" && strings.HasPrefix(ev.SysfsPath, dev.SysfsPath) {
		return true
	}
	if dev.DevNode != "" && ev.Metadata != nil {
		if dn := ev.Metadata["DEVNAME"]; dn != "" && ("/dev/"+dn == dev.DevNode || dn == dev.DevNode) {
			return true
		}
	}
	return false
}
