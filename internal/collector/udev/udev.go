package udev

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Info represents udevadm metadata for a sysfs device path.
type Info struct {
	DevNode    string
	Symlinks   []string
	Properties map[string]string
}

// QuerySyspath runs `udevadm info --query=all --path=<sysfsPath>` and parses the output.
func QuerySyspath(sysfsPath string) (*Info, error) {
	cmd := exec.Command("udevadm", "info", "--query=all", "--path="+sysfsPath)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("udevadm info: %w", err)
	}
	return ParseInfo(out), nil
}

// ParseInfo parses `udevadm info --query=all` output.
func ParseInfo(data []byte) *Info {
	info := &Info{Properties: make(map[string]string)}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "N: "):
			info.DevNode = "/dev/" + strings.TrimPrefix(line, "N: ")
		case strings.HasPrefix(line, "S: "):
			info.Symlinks = append(info.Symlinks, "/dev/"+strings.TrimPrefix(line, "S: "))
		case strings.HasPrefix(line, "E: "):
			kv := strings.SplitN(strings.TrimPrefix(line, "E: "), "=", 2)
			if len(kv) == 2 {
				info.Properties[kv[0]] = kv[1]
			}
		}
	}
	return info
}
