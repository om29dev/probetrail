package events

import (
	"testing"
	"time"

	"github.com/om29dev/probetrail/pkg/api"
)

func TestEngineDeduplication(t *testing.T) {
	eng := NewEngine(500 * time.Millisecond)
	now := time.Now().UTC()

	ev1 := &api.DeviceEvent{
		Timestamp: now,
		DeviceID:  "usb:1-1",
		Action:    "add",
		Source:    "netlink",
		Message:   "USB device connected",
	}
	ev2 := &api.DeviceEvent{
		Timestamp: now.Add(100 * time.Millisecond),
		DeviceID:  "usb:1-1",
		Action:    "add",
		Source:    "netlink",
		Message:   "USB device connected",
	}
	ev3 := &api.DeviceEvent{
		Timestamp: now.Add(600 * time.Millisecond),
		DeviceID:  "usb:1-1",
		Action:    "add",
		Source:    "netlink",
		Message:   "USB device connected",
	}

	if !eng.Process(ev1) {
		t.Fatal("expected ev1 to be accepted")
	}
	if eng.Process(ev2) {
		t.Fatal("expected ev2 to be deduplicated")
	}
	if !eng.Process(ev3) {
		t.Fatal("expected ev3 after window to be accepted")
	}
}
