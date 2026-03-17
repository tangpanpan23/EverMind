package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// DailyQuotaRepo 每日额度仓储
type DailyQuotaRepo struct {
	db *DB
}

// NewDailyQuotaRepo 创建额度仓储
func NewDailyQuotaRepo(db *DB) *DailyQuotaRepo {
	return &DailyQuotaRepo{db: db}
}

// GetOrCreate 获取或创建每日额度
func (r *DailyQuotaRepo) GetOrCreate(ctx context.Context, personID, userID string, date time.Time) (*domain.DailyQuota, error) {
	dateStr := date.Format("2006-01-02")
	id := fmt.Sprintf("%s_%s_%s", personID, userID, dateStr)

	// 先尝试获取
	quota, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if quota != nil {
		return quota, nil
	}

	// 不存在则创建
	quota = &domain.DailyQuota{
		ID:         id,
		PersonID:   personID,
		UserID:     userID,
		Date:       dateStr,
		UsedCount:  0,
		TotalCount: 3, // 每日免费 3 次
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	query := `
		INSERT INTO daily_quotas (id, person_id, user_id, date, used_count, total_count, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err = r.db.conn.ExecContext(ctx, query,
		quota.ID, quota.PersonID, quota.UserID, quota.Date,
		quota.UsedCount, quota.TotalCount, quota.CreatedAt, quota.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return quota, nil
}

// GetByID 根据 ID 获取额度
func (r *DailyQuotaRepo) GetByID(ctx context.Context, id string) (*domain.DailyQuota, error) {
	query := `
		SELECT id, person_id, user_id, date, used_count, total_count, created_at, updated_at
		FROM daily_quotas WHERE id = ?
	`
	q := &domain.DailyQuota{}
	err := r.db.conn.QueryRowContext(ctx, query, id).Scan(
		&q.ID, &q.PersonID, &q.UserID, &q.Date, &q.UsedCount, &q.TotalCount,
		&q.CreatedAt, &q.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return q, nil
}

// Increment 增加使用次数
func (r *DailyQuotaRepo) Increment(ctx context.Context, id string) error {
	query := `UPDATE daily_quotas SET used_count = used_count + 1, updated_at = ? WHERE id = ?`
	_, err := r.db.conn.ExecContext(ctx, query, time.Now(), id)
	return err
}

// AddQuota 增加额度（购买对话包后调用）
func (r *DailyQuotaRepo) AddQuota(ctx context.Context, id string, count int) error {
	query := `UPDATE daily_quotas SET total_count = total_count + ?, updated_at = ? WHERE id = ?`
	_, err := r.db.conn.ExecContext(ctx, query, count, time.Now(), id)
	return err
}
