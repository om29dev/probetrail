package netlink

import (
	"testing"

	"github.com/om29dev/probetrail/pkg/api"
)

func TestParseUevent(t *testing.T) {
	raw := []byte("add@/devices/pci0000:00/0000:00:14.0/usb1/1-1\x00ACTION=add\x00DEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1\x00SUBSYSTEM=usb\x00DRIVER=usb\x00")
	ev, err := ParseUevent(raw)
	if err != nil {
		t.Fatalf("ParseUevent failed: %v", err)
	}
	if ev.Action != "add" {
		t.Errorf("expected action add, got %s", ev.Action)
	}
	if ev.Subsystem != "usb" {
		t.Errorf("expected subsystem usb, got %s", ev.Subsystem)
	}
	if ev.Stage != api.StageDriverMatching {
		t.Errorf("expected stage %s, got %s", api.StageDriverMatching, ev.Stage)
	}
}
