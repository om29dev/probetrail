package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/om29dev/probetrail/pkg/api"
)

func TestStoreEventsAndSnapshots(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer st.Close()

	ev := api.DeviceEvent{
		ID:        "ev-1",
		Timestamp: time.Now().UTC(),
		DeviceID:  "usb:1-1",
		Action:    "add",
		Source:    "netlink",
		Stage:     api.StageKernelDetection,
		Message:   "USB device detected",
	}
	if err := st.SaveEvent(ev); err != nil {
		t.Fatalf("SaveEvent failed: %v", err)
	}

	evs, err := st.ListEvents("usb:1-1", 10)
	if err != nil || len(evs) != 1 {
		t.Fatalf("expected 1 event, got %d (err=%v)", len(evs), err)
	}

	dev := api.Device{ID: "usb:1-1", Name: "1-1", Driver: "cp210x"}
	if err := st.SaveSnapshot(dev); err != nil {
		t.Fatalf("SaveSnapshot failed: %v", err)
	}
	snap, err := st.LatestSnapshot("usb:1-1")
	if err != nil {
		t.Fatalf("LatestSnapshot failed: %v", err)
	}
	if snap.Driver != "cp210x" {
		t.Errorf("expected driver cp210x, got %s", snap.Driver)
	}
}
