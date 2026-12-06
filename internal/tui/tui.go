package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/om29dev/probetrail/pkg/api"
)

// Model is the Bubble Tea TUI model for browsing discovered devices.
type Model struct {
	devices []api.Device
	cursor  int
}

// NewModel creates a TUI model for the given device list.
func NewModel(devices []api.Device) Model {
	return Model{devices: devices}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.devices)-1 {
				m.cursor++
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	var b strings.Builder
	b.WriteString("ProbeTrail Device Inspector (j/k to move, q to quit)\n\n")
	for i, d := range m.devices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		fmt.Fprintf(&b, "%s %-20s %-8s %s\n", cursor, d.ID, d.Subsystem, d.Driver)
	}
	return b.String()
}
