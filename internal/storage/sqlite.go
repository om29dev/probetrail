package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/om29dev/probetrail/pkg/api"
	_ "modernc.org/sqlite"
)

// Store persists device events and snapshots in SQLite.
type Store struct {
	db *sql.DB
}

// Open opens or creates a SQLite database at path and initializes its schema.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS events (
	id TEXT PRIMARY KEY,
	timestamp DATETIME NOT NULL,
	device_id TEXT NOT NULL,
	action TEXT NOT NULL,
	source TEXT NOT NULL,
	stage TEXT,
	message TEXT,
	error TEXT
);
CREATE TABLE IF NOT EXISTS snapshots (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	timestamp DATETIME NOT NULL,
	device_id TEXT NOT NULL,
	payload TEXT NOT NULL
);`
	_, err := s.db.Exec(schema)
	return err
}

// SaveEvent inserts a DeviceEvent into the database.
func (s *Store) SaveEvent(ev api.DeviceEvent) error {
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO events (id, timestamp, device_id, action, source, stage, message, error) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ev.ID, ev.Timestamp.UTC(), ev.DeviceID, ev.Action, ev.Source, string(ev.Stage), ev.Message, ev.Error,
	)
	return err
}

// ListEvents returns historical events for a device ordered by timestamp descending.
func (s *Store) ListEvents(deviceID string, limit int) ([]api.DeviceEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT id, timestamp, device_id, action, source, stage, message, error FROM events WHERE device_id = ? ORDER BY timestamp DESC LIMIT ?`,
		deviceID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []api.DeviceEvent
	for rows.Next() {
		var ev api.DeviceEvent
		var stage string
		if err := rows.Scan(&ev.ID, &ev.Timestamp, &ev.DeviceID, &ev.Action, &ev.Source, &stage, &ev.Message, &ev.Error); err != nil {
			return nil, err
		}
		ev.Stage = api.LifecycleStage(stage)
		out = append(out, ev)
	}
	return out, rows.Err()
}

// SaveSnapshot stores a JSON snapshot of a Device.
func (s *Store) SaveSnapshot(dev api.Device) error {
	data, err := json.Marshal(dev)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO snapshots (timestamp, device_id, payload) VALUES (?, ?, ?)`,
		time.Now().UTC(), dev.ID, string(data),
	)
	return err
}

// LatestSnapshot retrieves the most recent saved snapshot for a device.
func (s *Store) LatestSnapshot(deviceID string) (*api.Device, error) {
	var payload string
	err := s.db.QueryRow(
		`SELECT payload FROM snapshots WHERE device_id = ? ORDER BY id DESC LIMIT 1`,
		deviceID,
	).Scan(&payload)
	if err != nil {
		return nil, err
	}
	var dev api.Device
	if err := json.Unmarshal([]byte(payload), &dev); err != nil {
		return nil, err
	}
	return &dev, nil
}
