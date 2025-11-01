package database

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

// OpenDatabase opens a SQLite database with WAL mode and creates tables
func OpenDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// Enable WAL mode for concurrency
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA temp_store=MEMORY",
	}

	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, err
		}
	}

	// Create FilTools tables if they don't exist
	if err := createTables(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS providers (
		provider_id TEXT PRIMARY KEY,
		last_seen TIMESTAMP,
		ask_price_per_gib_epoch REAL,
		min_piece_size INTEGER,
		max_piece_size INTEGER,
		verified_deals_supported BOOLEAN,
		ping_success_count INTEGER DEFAULT 0,
		ping_fail_count INTEGER DEFAULT 0,
		last_deal_success TIMESTAMP,
		reputation_score REAL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_providers_reputation ON providers(reputation_score DESC);
	CREATE INDEX IF NOT EXISTS idx_providers_last_seen ON providers(last_seen DESC);

	CREATE TABLE IF NOT EXISTS retrieval_checks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		deal_id INTEGER NOT NULL,
		provider_id TEXT NOT NULL,
		checked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		success BOOLEAN NOT NULL,
		sample_size INTEGER,
		success_count INTEGER,
		ttfb_ms INTEGER,
		avg_speed_mbps REAL,
		error_message TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_retrieval_checks_deal ON retrieval_checks(deal_id);
	CREATE INDEX IF NOT EXISTS idx_retrieval_checks_provider ON retrieval_checks(provider_id);

	CREATE TABLE IF NOT EXISTS deal_operations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		car_file TEXT NOT NULL,
		piece_cid TEXT NOT NULL,
		provider_id TEXT NOT NULL,
		state TEXT NOT NULL,
		progress REAL,
		upload_rate_mbps REAL,
		started_at TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		completed_at TIMESTAMP,
		error_message TEXT,
		daemon_pid INTEGER
	);

	CREATE INDEX IF NOT EXISTS idx_deal_ops_car ON deal_operations(car_file);
	CREATE INDEX IF NOT EXISTS idx_deal_ops_state ON deal_operations(state);
	`

	_, err := db.Exec(schema)
	return err
}
