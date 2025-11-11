package storage

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/nicklangstone/watering/internal/valve"
)

// Storage handles all database operations for the watering system.
// Following coding standards: using vertical slice approach, all storage logic in one place.
type Storage struct {
	db *sql.DB
}

// New creates a new storage instance and initializes the database.
func New(dbPath string) (*Storage, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	storage := &Storage{db: db}

	// Initialize schema
	if err := storage.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %v", err)
	}

	slog.Info("database initialized", slog.String("path", dbPath))

	return storage, nil
}

// initSchema creates the database tables if they don't exist.
func (s *Storage) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		valve_id INTEGER NOT NULL,
		valve_name TEXT NOT NULL,
		action TEXT NOT NULL,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		duration INTEGER,
		triggered_by TEXT DEFAULT 'manual'
	);

	CREATE INDEX IF NOT EXISTS idx_history_valve_id ON history(valve_id);
	CREATE INDEX IF NOT EXISTS idx_history_timestamp ON history(timestamp DESC);

	CREATE TABLE IF NOT EXISTS valve_state (
		valve_id INTEGER PRIMARY KEY,
		state TEXT NOT NULL,
		last_changed DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %v", err)
	}

	return nil
}

// AddHistoryEntry adds a new entry to the valve operation history.
func (s *Storage) AddHistoryEntry(entry valve.HistoryEntry) error {
	query := `
		INSERT INTO history (valve_id, valve_name, action, timestamp, duration, triggered_by)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(query,
		entry.ValveID,
		entry.ValveName,
		entry.Action,
		entry.Timestamp,
		entry.Duration,
		entry.TriggeredBy,
	)

	if err != nil {
		return fmt.Errorf("failed to add history entry: %v", err)
	}

	return nil
}

// GetHistory retrieves the operation history for a specific valve.
func (s *Storage) GetHistory(valveID int, limit int) ([]valve.HistoryEntry, error) {
	query := `
		SELECT id, valve_id, valve_name, action, timestamp, duration, triggered_by
		FROM history
		WHERE valve_id = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := s.db.Query(query, valveID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query history: %v", err)
	}
	defer rows.Close()

	return s.scanHistoryRows(rows)
}

// GetAllHistory retrieves the operation history for all valves.
func (s *Storage) GetAllHistory(limit int) ([]valve.HistoryEntry, error) {
	query := `
		SELECT id, valve_id, valve_name, action, timestamp, duration, triggered_by
		FROM history
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query all history: %v", err)
	}
	defer rows.Close()

	return s.scanHistoryRows(rows)
}

// scanHistoryRows scans database rows into HistoryEntry structs.
func (s *Storage) scanHistoryRows(rows *sql.Rows) ([]valve.HistoryEntry, error) {
	var entries []valve.HistoryEntry

	for rows.Next() {
		var entry valve.HistoryEntry
		var duration sql.NullInt64
		var triggeredBy sql.NullString

		err := rows.Scan(
			&entry.ID,
			&entry.ValveID,
			&entry.ValveName,
			&entry.Action,
			&entry.Timestamp,
			&duration,
			&triggeredBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan history row: %v", err)
		}

		if duration.Valid {
			entry.Duration = int(duration.Int64)
		}
		if triggeredBy.Valid {
			entry.TriggeredBy = triggeredBy.String
		}

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating history rows: %v", err)
	}

	return entries, nil
}

// SaveValveState saves the current state of a valve.
func (s *Storage) SaveValveState(valveID int, state valve.State) error {
	query := `
		INSERT INTO valve_state (valve_id, state, last_changed)
		VALUES (?, ?, ?)
		ON CONFLICT(valve_id) DO UPDATE SET
			state = excluded.state,
			last_changed = excluded.last_changed
	`

	_, err := s.db.Exec(query, valveID, string(state), time.Now())
	if err != nil {
		return fmt.Errorf("failed to save valve state: %v", err)
	}

	return nil
}

// LoadValveState loads the saved state of a valve.
func (s *Storage) LoadValveState(valveID int) (valve.State, error) {
	query := `SELECT state FROM valve_state WHERE valve_id = ?`

	var stateStr string
	err := s.db.QueryRow(query, valveID).Scan(&stateStr)
	if err == sql.ErrNoRows {
		return valve.StateUnknown, nil
	}
	if err != nil {
		return valve.StateUnknown, fmt.Errorf("failed to load valve state: %v", err)
	}

	return valve.State(stateStr), nil
}

// Close closes the database connection.
func (s *Storage) Close() error {
	slog.Info("closing database connection")
	return s.db.Close()
}

