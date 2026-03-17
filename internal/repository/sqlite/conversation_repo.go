package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// ConversationRepo 对话仓储
type ConversationRepo struct {
	db *DB
}

// NewConversationRepo 创建对话仓储
func NewConversationRepo(db *DB) *ConversationRepo {
	return &ConversationRepo{db: db}
}

// Create 创建对话记录
func (r *ConversationRepo) Create(ctx context.Context, conv *domain.Conversation) error {
	if conv.ID == "" {
		conv.ID = uuid.New().String()
	}
	conv.CreatedAt = time.Now()

	query := `
		INSERT INTO conversations (id, person_id, user_id, content, role, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		conv.ID, conv.PersonID, conv.UserID, conv.Content, conv.Role, conv.CreatedAt,
	)
	return err
}

// GetByPersonID 根据数字人 ID 获取对话历史
func (r *ConversationRepo) GetByPersonID(ctx context.Context, personID string, limit int) ([]*domain.Conversation, error) {
	query := `
		SELECT id, person_id, user_id, content, role, created_at
		FROM conversations WHERE person_id = ? ORDER BY created_at DESC LIMIT ?
	`
	rows, err := r.db.conn.QueryContext(ctx, query, personID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []*domain.Conversation
	for rows.Next() {
		c := &domain.Conversation{}
		err := rows.Scan(&c.ID, &c.PersonID, &c.UserID, &c.Content, &c.Role, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		conversations = append(conversations, c)
	}
	return conversations, rows.Err()
}

// GetByPersonAndUser 根据数字人和用户获取对话历史
func (r *ConversationRepo) GetByPersonAndUser(ctx context.Context, personID, userID string, limit int) ([]*domain.Conversation, error) {
	query := `
		SELECT id, person_id, user_id, content, role, created_at
		FROM conversations WHERE person_id = ? AND user_id = ? ORDER BY created_at DESC LIMIT ?
	`
	rows, err := r.db.conn.QueryContext(ctx, query, personID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []*domain.Conversation
	for rows.Next() {
		c := &domain.Conversation{}
		err := rows.Scan(&c.ID, &c.PersonID, &c.UserID, &c.Content, &c.Role, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		conversations = append(conversations, c)
	}
	return conversations, rows.Err()
}
