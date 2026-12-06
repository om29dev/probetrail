package sysfs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverAllAndInspect(t *testing.T) {
	root := t.TempDir()

	// Create mock USB device
	usbDev := filepath.Join(root, "bus/usb/devices/1-1")
	if err := os.MkdirAll(usbDev, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(usbDev, "idVendor"), []byte("10c4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(usbDev, "idProduct"), []byte("ea60\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(usbDev, "product"), []byte("CP2102 USB to UART Bridge\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create mock tty device
	ttyDev := filepath.Join(root, "class/tty/ttyUSB0")
	if err := os.MkdirAll(ttyDev, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ttyDev, "dev"), []byte("188:0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	disc := &Discoverer{Root: root}
	devices, err := disc.DiscoverAll()
	if err != nil {
		t.Fatalf("DiscoverAll failed: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devices))
	}

	dev, err := disc.Inspect("usb:1-1")
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if dev.VendorID != "10c4" || dev.ProductID != "ea60" {
		t.Errorf("unexpected vendor/product: %s:%s", dev.VendorID, dev.ProductID)
	}
	if dev.Properties["product"] != "CP2102 USB to UART Bridge" {
		t.Errorf("unexpected product property: %q", dev.Properties["product"])
	}

	tty, err := disc.Inspect("/dev/ttyUSB0")
	if err != nil {
		t.Fatalf("Inspect tty failed: %v", err)
	}
	if tty.Name != "ttyUSB0" {
		t.Errorf("expected ttyUSB0, got %s", tty.Name)
	}
}
