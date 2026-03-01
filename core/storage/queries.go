package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"time"

	"github.com/macdevkit/macdevkit/core/snapshot"
)

// SaveSnapshot stores a snapshot in the database.
func (db *DB) SaveSnapshot(ctx context.Context, s *snapshot.Snapshot) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}

	_, err = db.conn.ExecContext(ctx,
		`INSERT OR REPLACE INTO snapshots (id, name, created_at, hostname, arch, data) VALUES (?, ?, ?, ?, ?, ?)`,
		s.ID, s.Name, s.CreatedAt.Format(time.RFC3339), s.Hostname, s.Arch, data,
	)
	return err
}

// ListSnapshots returns all snapshots, most recent first.
func (db *DB) ListSnapshots(ctx context.Context) ([]*snapshot.Snapshot, error) {
	rows, err := db.conn.QueryContext(ctx, `SELECT id, name, created_at, hostname, arch, data FROM snapshots ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*snapshot.Snapshot
	for rows.Next() {
		var id, name, createdAt, hostname, arch string
		var data []byte
		if err := rows.Scan(&id, &name, &createdAt, &hostname, &arch, &data); err != nil {
			return nil, err
		}
		var s snapshot.Snapshot
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

// GetSnapshot retrieves a snapshot by ID.
func (db *DB) GetSnapshot(ctx context.Context, id string) (*snapshot.Snapshot, error) {
	var data []byte
	err := db.conn.QueryRowContext(ctx, `SELECT data FROM snapshots WHERE id = ?`, id).Scan(&data)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s snapshot.Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// DeleteSnapshot removes a snapshot by ID.
func (db *DB) DeleteSnapshot(ctx context.Context, id string) error {
	_, err := db.conn.ExecContext(ctx, `DELETE FROM snapshots WHERE id = ?`, id)
	return err
}

// RecordBrewHistory records a brew action for history.
func (db *DB) RecordBrewHistory(ctx context.Context, action, formula, oldVersion, newVersion string) error {
	_, err := db.conn.ExecContext(ctx,
		`INSERT INTO brew_history (timestamp, action, formula, old_version, new_version) VALUES (?, ?, ?, ?, ?)`,
		time.Now().UTC().Format(time.RFC3339), action, formula, oldVersion, newVersion,
	)
	return err
}

// SaveAIPlan stores an AI-generated plan.
func (db *DB) SaveAIPlan(ctx context.Context, id, intent string, planJSON []byte) error {
	_, err := db.conn.ExecContext(ctx,
		`INSERT OR REPLACE INTO ai_plans (id, intent, plan_json, created_at) VALUES (?, ?, ?, ?)`,
		id, intent, planJSON, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

// ListAIPlans returns recent AI plans.
func (db *DB) ListAIPlans(ctx context.Context, limit int) ([]struct {
	ID        string
	Intent    string
	PlanJSON  []byte
	CreatedAt string
}, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.conn.QueryContext(ctx,
		`SELECT id, intent, plan_json, created_at FROM ai_plans ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []struct {
		ID        string
		Intent    string
		PlanJSON  []byte
		CreatedAt string
	}
	for rows.Next() {
		var r struct {
			ID        string
			Intent    string
			PlanJSON  []byte
			CreatedAt string
		}
		if err := rows.Scan(&r.ID, &r.Intent, &r.PlanJSON, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// DefaultDBPath returns the default path for the SQLite database.
// Uses MACDEVKIT_DB env if set, else ./macdevkit.db in current directory.
func DefaultDBPath() string {
	if p := os.Getenv("MACDEVKIT_DB"); p != "" {
		return p
	}
	return "macdevkit.db"
}
