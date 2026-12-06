package systemd

import (
	"fmt"
	"os/exec"
	"strings"
)

// UnitStatus represents the state of a systemd unit.
type UnitStatus struct {
	Name        string
	ActiveState string
	SubState    string
}

// CheckUnit queries systemd for a unit's ActiveState and SubState.
func CheckUnit(unit string) (*UnitStatus, error) {
	cmd := exec.Command("systemctl", "show", unit, "--property=ActiveState,SubState")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("systemctl show %s: %w", unit, err)
	}
	status := &UnitStatus{Name: unit}
	for _, line := range strings.Split(string(out), "\n") {
		kv := strings.SplitN(strings.TrimSpace(line), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "ActiveState":
			status.ActiveState = kv[1]
		case "SubState":
			status.SubState = kv[1]
		}
	}
	return status, nil
}
