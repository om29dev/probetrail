package sysfs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/om29dev/probetrail/pkg/api"
)

// Discoverer reads Linux sysfs to discover hardware devices.
type Discoverer struct {
	Root string
}

// NewDiscoverer creates a Discoverer rooted at /sys.
func NewDiscoverer() *Discoverer {
	return &Discoverer{Root: "/sys"}
}

// DiscoverAll scans USB, PCI, network, block, and tty subsystems in sysfs.
func (d *Discoverer) DiscoverAll() ([]api.Device, error) {
	var devices []api.Device

	scanners := []struct {
		relPath   string
		subsystem string
		bus       string
	}{
		{"bus/usb/devices", "usb", "usb"},
		{"bus/pci/devices", "pci", "pci"},
		{"class/net", "net", ""},
		{"class/block", "block", ""},
		{"class/tty", "tty", ""},
	}

	for _, sc := range scanners {
		dir := filepath.Join(d.Root, sc.relPath)
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", dir, err)
		}

		for _, entry := range entries {
			fullPath := filepath.Join(dir, entry.Name())
			resolved, err := filepath.EvalSymlinks(fullPath)
			if err != nil {
				resolved = fullPath
			}

			dev := d.readDevice(entry.Name(), resolved, sc.subsystem, sc.bus)
			devices = append(devices, dev)
		}
	}

	return devices, nil
}

// Inspect finds a single device by ID, name, devnode, or sysfs path.
func (d *Discoverer) Inspect(query string) (*api.Device, error) {
	devices, err := d.DiscoverAll()
	if err != nil {
		return nil, err
	}

	for i := range devices {
		dev := &devices[i]
		if dev.ID == query || dev.Name == query || dev.DevNode == query || dev.SysfsPath == query {
			return dev, nil
		}
	}
	return nil, fmt.Errorf("device %q not found in sysfs", query)
}

func (d *Discoverer) readDevice(name, sysfsPath, subsystem, bus string) api.Device {
	dev := api.Device{
		ID:         fmt.Sprintf("%s:%s", subsystem, name),
		Name:       name,
		Subsystem:  subsystem,
		Bus:        bus,
		SysfsPath:  sysfsPath,
		Properties: make(map[string]string),
	}

	if v := readAttr(sysfsPath, "idVendor"); v != "" {
		dev.VendorID = v
	} else if v := readAttr(sysfsPath, "vendor"); v != "" {
		dev.VendorID = v
	}

	if p := readAttr(sysfsPath, "idProduct"); p != "" {
		dev.ProductID = p
	} else if p := readAttr(sysfsPath, "device"); p != "" {
		dev.ProductID = p
	}

	if c := readAttr(sysfsPath, "bDeviceClass"); c != "" {
		dev.Class = c
	} else if c := readAttr(sysfsPath, "class"); c != "" {
		dev.Class = c
	}

	if prod := readAttr(sysfsPath, "product"); prod != "" {
		dev.Properties["product"] = prod
	}
	if mfg := readAttr(sysfsPath, "manufacturer"); mfg != "" {
		dev.Properties["manufacturer"] = mfg
	}

	// Read bound driver from symlink
	driverLink := filepath.Join(sysfsPath, "driver")
	if target, err := os.Readlink(driverLink); err == nil {
		dev.Driver = filepath.Base(target)
	}

	// Infer /dev node for block and tty
	if subsystem == "block" || subsystem == "tty" {
		if _, err := os.Stat(filepath.Join(sysfsPath, "dev")); err == nil {
			dev.DevNode = filepath.Join("/dev", name)
		}
	}

	return dev
}

func readAttr(dir, attr string) string {
	data, err := os.ReadFile(filepath.Join(dir, attr))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
