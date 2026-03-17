package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// UserRepo 用户仓储
type UserRepo struct {
	db *DB
}

// NewUserRepo 创建用户仓储
func NewUserRepo(db *DB) *UserRepo {
	return &UserRepo{db: db}
}

// Create 创建用户
func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	query := `
		INSERT INTO users (id, open_id, phone, nickname, avatar_url, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		user.ID, user.OpenID, user.Phone, user.Nickname, user.AvatarURL, user.Role,
		user.CreatedAt, user.UpdatedAt,
	)
	return err
}

// GetByID 根据 ID 获取用户
func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	query := `
		SELECT id, open_id, phone, nickname, avatar_url, role, created_at, updated_at
		FROM users WHERE id = ?
	`
	user := &domain.User{}
	err := r.db.conn.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.OpenID, &user.Phone, &user.Nickname, &user.AvatarURL,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetByOpenID 根据 OpenID 获取用户
func (r *UserRepo) GetByOpenID(ctx context.Context, openID string) (*domain.User, error) {
	query := `
		SELECT id, open_id, phone, nickname, avatar_url, role, created_at, updated_at
		FROM users WHERE open_id = ?
	`
	user := &domain.User{}
	err := r.db.conn.QueryRowContext(ctx, query, openID).Scan(
		&user.ID, &user.OpenID, &user.Phone, &user.Nickname, &user.AvatarURL,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Update 更新用户
func (r *UserRepo) Update(ctx context.Context, user *domain.User) error {
	user.UpdatedAt = time.Now()
	query := `
		UPDATE users SET phone=?, nickname=?, avatar_url=?, role=?, updated_at=?
		WHERE id=?
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		user.Phone, user.Nickname, user.AvatarURL, user.Role, user.UpdatedAt, user.ID,
	)
	return err
}
