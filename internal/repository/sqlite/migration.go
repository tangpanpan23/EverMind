package sqlite

import (
	"fmt"
)

// migrate 执行数据库迁移
func (db *DB) migrate() error {
	migrations := []string{
		// users 表
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			open_id TEXT UNIQUE,
			phone TEXT,
			nickname TEXT NOT NULL,
			avatar_url TEXT,
			role TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,

		// deceased 表
		`CREATE TABLE IF NOT EXISTS deceased (
			id TEXT PRIMARY KEY,
			creator_id TEXT NOT NULL,
			name TEXT NOT NULL,
			gender TEXT,
			birth_date DATE,
			death_date DATE,
			bio TEXT,
			avatar_url TEXT,
			status TEXT DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (creator_id) REFERENCES users(id)
		);`,

		// death_proofs 表
		`CREATE TABLE IF NOT EXISTS death_proofs (
			id TEXT PRIMARY KEY,
			deceased_id TEXT NOT NULL,
			death_cert_url TEXT,
			relation_proof_url TEXT,
			consent_letter_url TEXT,
			status TEXT DEFAULT 'pending',
			rejected_reason TEXT,
			reviewed_at DATETIME,
			reviewer_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (deceased_id) REFERENCES deceased(id)
		);`,

		// family_relations 表
		`CREATE TABLE IF NOT EXISTS family_relations (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			deceased_id TEXT NOT NULL,
			relation TEXT NOT NULL,
			is_primary BOOLEAN DEFAULT FALSE,
			verified_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (deceased_id) REFERENCES deceased(id),
			UNIQUE(user_id, deceased_id)
		);`,

		// digital_persons 表
		`CREATE TABLE IF NOT EXISTS digital_persons (
			id TEXT PRIMARY KEY,
			deceased_id TEXT NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			access_mode TEXT DEFAULT 'invite',
			memory_events TEXT,
			personality TEXT,
			voice_model_url TEXT,
			avatar_model_url TEXT,
			status TEXT DEFAULT 'active',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (deceased_id) REFERENCES deceased(id)
		);`,

		// memories 表
		`CREATE TABLE IF NOT EXISTS memories (
			id TEXT PRIMARY KEY,
			person_id TEXT NOT NULL,
			title TEXT,
			content TEXT NOT NULL,
			event_date DATE,
			emotion TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (person_id) REFERENCES digital_persons(id)
		);`,

		// conversations 表
		`CREATE TABLE IF NOT EXISTS conversations (
			id TEXT PRIMARY KEY,
			person_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			role TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (person_id) REFERENCES digital_persons(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,

		// daily_quotas 表
		`CREATE TABLE IF NOT EXISTS daily_quotas (
			id TEXT PRIMARY KEY,
			person_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			date DATE NOT NULL,
			used_count INTEGER DEFAULT 0,
			total_count INTEGER DEFAULT 3,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(person_id, user_id, date),
			FOREIGN KEY (person_id) REFERENCES digital_persons(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,

		// import_jobs 表
		`CREATE TABLE IF NOT EXISTS import_jobs (
			id TEXT PRIMARY KEY,
			deceased_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			data_type TEXT NOT NULL,
			file_url TEXT,
			status TEXT DEFAULT 'pending',
			error_message TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			completed_at DATETIME,
			FOREIGN KEY (deceased_id) REFERENCES deceased(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,

		// orders 表
		`CREATE TABLE IF NOT EXISTS orders (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			person_id TEXT,
			product_type TEXT NOT NULL,
			amount INTEGER NOT NULL,
			status TEXT DEFAULT 'pending',
			paid_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (person_id) REFERENCES digital_persons(id)
		);`,

		// subscriptions 表
		`CREATE TABLE IF NOT EXISTS subscriptions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			person_id TEXT NOT NULL,
			product_type TEXT NOT NULL,
			start_date DATE NOT NULL,
			end_date DATE NOT NULL,
			status TEXT DEFAULT 'active',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (person_id) REFERENCES digital_persons(id)
		);`,

		// 创建索引
		`CREATE INDEX IF NOT EXISTS idx_conversations_person ON conversations(person_id);`,
		`CREATE INDEX IF NOT EXISTS idx_conversations_user ON conversations(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_daily_quotas_date ON daily_quotas(date);`,
		`CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id);`,
	}

	for i, query := range migrations {
		if _, err := db.conn.Exec(query); err != nil {
			return fmt.Errorf("migration %d failed: %w", i, err)
		}
	}

	return nil
}
