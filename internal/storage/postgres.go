package storage

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"vigilant-executor/internal/config"
)

var DB *sql.DB

func InitDB(cfg *config.Config) (*sql.DB, error) {
	dsn := cfg.GetDSN()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connection established")

	DB = db
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	log.Println("Running executor migrations...")

	migrations := []string{
		`CREATE TABLE IF NOT EXISTS languages (
			id SERIAL PRIMARY KEY,
			name VARCHAR(50) UNIQUE NOT NULL,
			display_name VARCHAR(100) NOT NULL,
			version VARCHAR(50),
			is_enabled BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_languages_enabled ON languages(is_enabled)`,
		`CREATE TABLE IF NOT EXISTS submissions (
			id BIGSERIAL PRIMARY KEY,
			language_id INTEGER NOT NULL REFERENCES languages(id),
			source_code TEXT NOT NULL,
			status VARCHAR(50) DEFAULT 'queued',
			stdout TEXT,
			stderr TEXT,
			exit_code INTEGER,
			execution_time DECIMAL(10, 3),
			submitted_at TIMESTAMP DEFAULT NOW(),
			completed_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		`INSERT INTO languages (name, display_name, version) VALUES
		('python', 'Python', '3.11'),
		('javascript', 'JavaScript (Node.js)', '20'),
		('c', 'C (GCC)', '11.2.0'),
		('cpp', 'C++ (G++)', '11.2.0'),
		('go', 'Go', '1.21'),
		('java', 'Java', '17')
		ON CONFLICT (name) DO NOTHING`,
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	log.Println("Executor migrations completed")
	return nil
}
