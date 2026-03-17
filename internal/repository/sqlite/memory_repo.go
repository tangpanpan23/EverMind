package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// MemoryRepo 记忆仓储
type MemoryRepo struct {
	db *DB
}

// NewMemoryRepo 创建记忆仓储
func NewMemoryRepo(db *DB) *MemoryRepo {
	return &MemoryRepo{db: db}
}

// Create 创建记忆
func (r *MemoryRepo) Create(ctx context.Context, memory *domain.Memory) error {
	if memory.ID == "" {
		memory.ID = uuid.New().String()
	}
	now := time.Now()
	memory.CreatedAt = now

	query := `
		INSERT INTO memories (id, person_id, title, content, event_date, emotion, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		memory.ID, memory.PersonID, memory.Title, memory.Content, memory.EventDate, memory.Emotion, memory.CreatedAt,
	)
	return err
}

// GetByPersonID 根据数字人 ID 获取记忆列表
func (r *MemoryRepo) GetByPersonID(ctx context.Context, personID string) ([]*domain.Memory, error) {
	query := `
		SELECT id, person_id, title, content, event_date, emotion, created_at
		FROM memories WHERE person_id = ? ORDER BY event_date DESC
	`
	rows, err := r.db.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var memories []*domain.Memory
	for rows.Next() {
		m := &domain.Memory{}
		err := rows.Scan(&m.ID, &m.PersonID, &m.Title, &m.Content, &m.EventDate, &m.Emotion, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		memories = append(memories, m)
	}
	return memories, rows.Err()
}

// GetByID 根据 ID 获取记忆
func (r *MemoryRepo) GetByID(ctx context.Context, id string) (*domain.Memory, error) {
	query := `
		SELECT id, person_id, title, content, event_date, emotion, created_at
		FROM memories WHERE id = ?
	`
	m := &domain.Memory{}
	err := r.db.conn.QueryRowContext(ctx, query, id).Scan(
		&m.ID, &m.PersonID, &m.Title, &m.Content, &m.EventDate, &m.Emotion, &m.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

// Delete 删除记忆
func (r *MemoryRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM memories WHERE id = ?`
	_, err := r.db.conn.ExecContext(ctx, query, id)
	return err
}
