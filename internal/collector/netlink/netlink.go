package netlink

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/om29dev/probetrail/pkg/api"
)

// ParseUevent parses a raw kernel kobject uevent payload into a DeviceEvent.
func ParseUevent(raw []byte) (*api.DeviceEvent, error) {
	parts := bytes.Split(raw, []byte{0})
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty uevent")
	}

	meta := make(map[string]string)
	for _, p := range parts[1:] {
		if len(p) == 0 {
			continue
		}
		kv := strings.SplitN(string(p), "=", 2)
		if len(kv) == 2 {
			meta[kv[0]] = kv[1]
		}
	}

	action := meta["ACTION"]
	devpath := meta["DEVPATH"]
	subsystem := meta["SUBSYSTEM"]
	if action == "" && devpath == "" {
		return nil, fmt.Errorf("malformed uevent: missing ACTION and DEVPATH")
	}

	stage := api.StageKernelDetection
	if meta["DRIVER"] != "" {
		stage = api.StageDriverMatching
	}
	if meta["DEVNAME"] != "" {
		stage = api.StageDeviceRegistration
	}

	return &api.DeviceEvent{
		Timestamp: time.Now().UTC(),
		DeviceID:  fmt.Sprintf("%s:%s", subsystem, devpath),
		SysfsPath: "/sys" + devpath,
		Subsystem: subsystem,
		Action:    action,
		Source:    "netlink",
		Stage:     stage,
		Message:   fmt.Sprintf("%s %s (%s)", action, devpath, subsystem),
		Metadata:  meta,
	}, nil
}

// Listen opens a NETLINK_KOBJECT_UEVENT socket and streams parsed events until ctx is cancelled.
func Listen(ctx context.Context, out chan<- api.DeviceEvent) error {
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW, syscall.NETLINK_KOBJECT_UEVENT)
	if err != nil {
		return fmt.Errorf("netlink socket: %w", err)
	}
	defer syscall.Close(fd)

	sa := &syscall.SockaddrNetlink{
		Family: syscall.AF_NETLINK,
		Groups: 1, // kernel uevents
	}
	if err := syscall.Bind(fd, sa); err != nil {
		return fmt.Errorf("netlink bind: %w", err)
	}

	// Set non-blocking or timeout so context cancellation is respected.
	tv := syscall.Timeval{Sec: 0, Usec: 500000}
	_ = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)

	buf := make([]byte, 8192)
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		n, _, err := syscall.Recvfrom(fd, buf, 0)
		if err != nil {
			if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK || err == syscall.EINTR {
				continue
			}
			return fmt.Errorf("netlink recv: %w", err)
		}

		ev, err := ParseUevent(buf[:n])
		if err != nil {
			continue
		}
		select {
		case out <- *ev:
		case <-ctx.Done():
			return nil
		}
	}
}
