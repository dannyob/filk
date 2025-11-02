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
	// Crawl results - immutable log of all SP tests
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS crawl_results (
			provider_id TEXT NOT NULL,
			crawled_at TIMESTAMP NOT NULL,
			reachable BOOLEAN NOT NULL,
			ping_ms INTEGER,
			protocols TEXT,
			ask_price REAL,
			multiaddrs TEXT,
			PRIMARY KEY (provider_id, crawled_at)
		)
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_crawl_recent
		ON crawl_results(crawled_at DESC)
	`)
	if err != nil {
		return err
	}

	// SP Pool - working set with lifecycle tracking
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS sp_pool (
			provider_id TEXT PRIMARY KEY,
			status TEXT NOT NULL CHECK(status IN (
				'candidate',
				'in_use',
				'active',
				'deal_failed',
				'retrieval_failed'
			)),
			added_at TIMESTAMP NOT NULL,
			last_used TIMESTAMP,

			deal_attempts INTEGER DEFAULT 0,
			deal_successes INTEGER DEFAULT 0,
			retrieval_attempts INTEGER DEFAULT 0,
			retrieval_successes INTEGER DEFAULT 0,

			last_crawl_price REAL,
			last_crawl_protocols TEXT,

			last_deal_timestamp TIMESTAMP,
			last_deal_error TEXT
		)
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_sp_pool_status
		ON sp_pool(status)
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_sp_pool_price
		ON sp_pool(last_crawl_price)
		WHERE status IN ('candidate', 'active')
	`)
	if err != nil {
		return err
	}

	// Deals - audit trail of all deal attempts
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS deals (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			provider_id TEXT NOT NULL,
			car_file TEXT NOT NULL,
			piece_cid TEXT NOT NULL,
			attempted_at TIMESTAMP NOT NULL,
			success BOOLEAN NOT NULL,
			error_message TEXT,
			FOREIGN KEY (provider_id) REFERENCES sp_pool(provider_id)
		)
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_deals_provider
		ON deals(provider_id)
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_deals_car
		ON deals(car_file)
	`)
	if err != nil {
		return err
	}

	// System cache for StateListMiners and other chain data
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS system_cache (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	return nil
}
