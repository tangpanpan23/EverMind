package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// OrderRepo 订单仓储
type OrderRepo struct {
	db *DB
}

// NewOrderRepo 创建订单仓储
func NewOrderRepo(db *DB) *OrderRepo {
	return &OrderRepo{db: db}
}

// Create 创建订单
func (r *OrderRepo) Create(ctx context.Context, order *domain.Order) error {
	if order.ID == "" {
		order.ID = uuid.New().String()
	}
	now := time.Now()
	order.CreatedAt = now

	query := `
		INSERT INTO orders (id, user_id, person_id, product_type, amount, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		order.ID, order.UserID, order.PersonID, order.ProductType,
		order.Amount, order.Status, order.CreatedAt,
	)
	return err
}

// GetByID 根据 ID 获取订单
func (r *OrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	query := `
		SELECT id, user_id, person_id, product_type, amount, status, paid_at, created_at
		FROM orders WHERE id = ?
	`
	o := &domain.Order{}
	err := r.db.conn.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.UserID, &o.PersonID, &o.ProductType, &o.Amount,
		&o.Status, &o.PaidAt, &o.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return o, nil
}

// UpdateStatus 更新订单状态
func (r *OrderRepo) UpdateStatus(ctx context.Context, id, status string) error {
	query := `UPDATE orders SET status = ?, paid_at = ? WHERE id = ?`
	var paidAt interface{}
	if status == "paid" {
		paidAt = time.Now()
	}
	_, err := r.db.conn.ExecContext(ctx, query, status, paidAt, id)
	return err
}

// GetByUser 获取用户订单列表
func (r *OrderRepo) GetByUser(ctx context.Context, userID string) ([]*domain.Order, error) {
	query := `
		SELECT id, user_id, person_id, product_type, amount, status, paid_at, created_at
		FROM orders WHERE user_id = ? ORDER BY created_at DESC
	`
	rows, err := r.db.conn.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		o := &domain.Order{}
		err := rows.Scan(&o.ID, &o.UserID, &o.PersonID, &o.ProductType, &o.Amount, &o.Status, &o.PaidAt, &o.CreatedAt)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}
