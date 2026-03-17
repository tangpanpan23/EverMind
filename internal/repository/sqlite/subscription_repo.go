package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// SubscriptionRepo 订阅仓储
type SubscriptionRepo struct {
	db *DB
}

// NewSubscriptionRepo 创建订阅仓储
func NewSubscriptionRepo(db *DB) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

// Create 创建订阅
func (r *SubscriptionRepo) Create(ctx context.Context, sub *domain.Subscription) error {
	if sub.ID == "" {
		sub.ID = uuid.New().String()
	}
	now := time.Now()
	sub.CreatedAt = now

	query := `
		INSERT INTO subscriptions (id, user_id, person_id, product_type, start_date, end_date, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		sub.ID, sub.UserID, sub.PersonID, sub.ProductType,
		sub.StartDate, sub.EndDate, sub.Status, sub.CreatedAt,
	)
	return err
}

// GetByPerson 根据数字人获取订阅
func (r *SubscriptionRepo) GetByPerson(ctx context.Context, personID string) ([]*domain.Subscription, error) {
	query := `
		SELECT id, user_id, person_id, product_type, start_date, end_date, status, created_at
		FROM subscriptions WHERE person_id = ? ORDER BY end_date DESC
	`
	rows, err := r.db.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*domain.Subscription
	for rows.Next() {
		s := &domain.Subscription{}
		err := rows.Scan(&s.ID, &s.UserID, &s.PersonID, &s.ProductType, &s.StartDate, &s.EndDate, &s.Status, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

// GetActive 获取有效订阅
func (r *SubscriptionRepo) GetActive(ctx context.Context, personID string) (*domain.Subscription, error) {
	query := `
		SELECT id, user_id, person_id, product_type, start_date, end_date, status, created_at
		FROM subscriptions WHERE person_id = ? AND status = 'active' AND end_date >= date('now')
		ORDER BY end_date DESC LIMIT 1
	`
	s := &domain.Subscription{}
	err := r.db.conn.QueryRowContext(ctx, query, personID).Scan(
		&s.ID, &s.UserID, &s.PersonID, &s.ProductType, &s.StartDate, &s.EndDate, &s.Status, &s.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// UpdateStatus 更新订阅状态
func (r *SubscriptionRepo) UpdateStatus(ctx context.Context, id, status string) error {
	query := `UPDATE subscriptions SET status = ? WHERE id = ?`
	_, err := r.db.conn.ExecContext(ctx, query, status, id)
	return err
}
