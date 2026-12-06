package events

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/om29dev/probetrail/pkg/api"
)

// Engine normalizes and deduplicates incoming device events.
type Engine struct {
	mu     sync.Mutex
	seen   map[string]time.Time
	window time.Duration
}

// NewEngine creates an event processing engine with the given deduplication window.
func NewEngine(dedupWindow time.Duration) *Engine {
	if dedupWindow <= 0 {
		dedupWindow = 250 * time.Millisecond
	}
	return &Engine{
		seen:   make(map[string]time.Time),
		window: dedupWindow,
	}
}

// Process normalizes an event and returns false if it is a duplicate within the window.
func (e *Engine) Process(ev *api.DeviceEvent) bool {
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	if ev.ID == "" {
		ev.ID = hashEvent(ev)
	}

	key := fmt.Sprintf("%s|%s|%s|%s", ev.Source, ev.Action, ev.DeviceID, ev.Message)
	e.mu.Lock()
	defer e.mu.Unlock()

	if last, ok := e.seen[key]; ok && ev.Timestamp.Sub(last) < e.window {
		return false
	}
	e.seen[key] = ev.Timestamp
	return true
}

func hashEvent(ev *api.DeviceEvent) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%d", ev.Source, ev.Action, ev.DeviceID, ev.Timestamp.UnixNano())))
	return hex.EncodeToString(h[:8])
}
