package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func New(dataSourceName string) (*DB, error) {
	if dataSourceName == "" {
		dataSourceName = "file:evermind.db?_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	d := &DB{DB: db}
	if err := d.migrate(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *DB) migrate() error {
	// 简化：仅创建核心表
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			open_id TEXT,
			phone TEXT,
			nickname TEXT,
			avatar_url TEXT,
			role TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS deceased (
			id TEXT PRIMARY KEY,
			real_name TEXT,
			birth_date TEXT,
			death_date TEXT,
			biography TEXT,
			created_by_user_id TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS death_proofs (
			id TEXT PRIMARY KEY,
			deceased_id TEXT,
			death_cert_url TEXT,
			relation_proof_url TEXT,
			consent_doc_url TEXT,
			status TEXT,
			reject_reason TEXT,
			submitted_by_user_id TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS family_relations (
			id TEXT PRIMARY KEY,
			user_id TEXT,
			deceased_id TEXT,
			relation TEXT,
			is_primary INTEGER,
			verified_at TEXT,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS digital_persons (
			id TEXT PRIMARY KEY,
			deceased_id TEXT,
			name TEXT,
			avatar_url TEXT,
			voice_model_id TEXT,
			lora_model_id TEXT,
			memory_graph_id TEXT,
			access_mode TEXT,
			status TEXT,
			created_by_user_id TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS memory_nodes (
			id TEXT PRIMARY KEY,
			person_id TEXT,
			event TEXT,
			description TEXT,
			occurred_at TEXT,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS conversations (
			id TEXT PRIMARY KEY,
			person_id TEXT,
			visitor_id TEXT,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			conversation_id TEXT,
			role TEXT,
			content TEXT,
			audio_url TEXT,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS daily_quotas (
			user_id TEXT,
			person_id TEXT,
			date TEXT,
			used_count INTEGER DEFAULT 0,
			free_limit INTEGER DEFAULT 3,
			paid_total INTEGER DEFAULT 0,
			updated_at TEXT,
			PRIMARY KEY (user_id, person_id, date)
		)`,
		`CREATE TABLE IF NOT EXISTS import_jobs (
			id TEXT PRIMARY KEY,
			deceased_id TEXT,
			data_type TEXT,
			file_url TEXT,
			extra_payload TEXT,
			status TEXT,
			created_by TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS orders (
			id TEXT PRIMARY KEY,
			user_id TEXT,
			person_id TEXT,
			product_type TEXT,
			amount_cents INTEGER,
			status TEXT,
			paid_at TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS subscriptions (
			id TEXT PRIMARY KEY,
			person_id TEXT,
			user_id TEXT,
			expires_at TEXT,
			notify_30 INTEGER,
			notify_7 INTEGER,
			notify_1 INTEGER,
			created_at TEXT,
			updated_at TEXT
		)`,
	}
	for _, q := range queries {
		if _, err := d.Exec(q); err != nil {
			return fmt.Errorf("migrate %w", err)
		}
	}
	return nil
}

// InMemory 返回内存 SQLite 连接，便于测试
func InMemory() (*DB, error) {
	return New("file::memory:?cache=shared")
}

var (
	mu   sync.Mutex
	conn *sql.DB
)

func Open(ctx context.Context, dsn string) (*DB, error) {
	mu.Lock()
	defer mu.Unlock()
	if conn != nil {
		return &DB{conn}, nil
	}
	return New(dsn)
}
