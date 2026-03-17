package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// ImportJobRepo 导入任务仓储
type ImportJobRepo struct {
	db *DB
}

// NewImportJobRepo 创建导入任务仓储
func NewImportJobRepo(db *DB) *ImportJobRepo {
	return &ImportJobRepo{db: db}
}

// Create 创建导入任务
func (r *ImportJobRepo) Create(ctx context.Context, job *domain.ImportJob) error {
	if job.ID == "" {
		job.ID = uuid.New().String()
	}
	now := time.Now()
	job.CreatedAt = now

	query := `
		INSERT INTO import_jobs (id, deceased_id, user_id, data_type, file_url, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		job.ID, job.DeceasedID, job.UserID, job.DataType, job.FileURL, job.Status, job.CreatedAt,
	)
	return err
}

// GetByID 根据 ID 获取任务
func (r *ImportJobRepo) GetByID(ctx context.Context, id string) (*domain.ImportJob, error) {
	query := `
		SELECT id, deceased_id, user_id, data_type, file_url, status, error_message, created_at, completed_at
		FROM import_jobs WHERE id = ?
	`
	j := &domain.ImportJob{}
	err := r.db.conn.QueryRowContext(ctx, query, id).Scan(
		&j.ID, &j.DeceasedID, &j.UserID, &j.DataType, &j.FileURL, &j.Status,
		&j.ErrorMessage, &j.CreatedAt, &j.CompletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return j, nil
}

// GetByDeceased 根据逝者 ID 获取任务列表
func (r *ImportJobRepo) GetByDeceased(ctx context.Context, deceasedID string) ([]*domain.ImportJob, error) {
	query := `
		SELECT id, deceased_id, user_id, data_type, file_url, status, error_message, created_at, completed_at
		FROM import_jobs WHERE deceased_id = ? ORDER BY created_at DESC
	`
	rows, err := r.db.conn.QueryContext(ctx, query, deceasedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*domain.ImportJob
	for rows.Next() {
		j := &domain.ImportJob{}
		err := rows.Scan(&j.ID, &j.DeceasedID, &j.UserID, &j.DataType, &j.FileURL, &j.Status, &j.ErrorMessage, &j.CreatedAt, &j.CompletedAt)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// UpdateStatus 更新任务状态
func (r *ImportJobRepo) UpdateStatus(ctx context.Context, id, status, errorMessage string) error {
	query := `UPDATE import_jobs SET status = ?, error_message = ?, completed_at = ? WHERE id = ?`
	var completedAt interface{}
	if status == "done" || status == "failed" {
		completedAt = time.Now()
	}
	_, err := r.db.conn.ExecContext(ctx, query, status, errorMessage, completedAt, id)
	return err
}
