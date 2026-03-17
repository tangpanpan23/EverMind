package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// DeceasedRepo 逝者仓储
type DeceasedRepo struct {
	db *DB
}

// NewDeceasedRepo 创建逝者仓储
func NewDeceasedRepo(db *DB) *DeceasedRepo {
	return &DeceasedRepo{db: db}
}

// Create 创建逝者档案
func (r *DeceasedRepo) Create(ctx context.Context, deceased *domain.Deceased) error {
	if deceased.ID == "" {
		deceased.ID = uuid.New().String()
	}
	now := time.Now()
	deceased.CreatedAt = now
	deceased.UpdatedAt = now

	query := `
		INSERT INTO deceased (id, creator_id, name, gender, birth_date, death_date, bio, avatar_url, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		deceased.ID, deceased.CreatorID, deceased.Name, deceased.Gender,
		deceased.BirthDate, deceased.DeathDate, deceased.Bio, deceased.AvatarURL,
		deceased.Status, deceased.CreatedAt, deceased.UpdatedAt,
	)
	return err
}

// GetByID 根据 ID 获取逝者
func (r *DeceasedRepo) GetByID(ctx context.Context, id string) (*domain.Deceased, error) {
	query := `
		SELECT id, creator_id, name, gender, birth_date, death_date, bio, avatar_url, status, created_at, updated_at
		FROM deceased WHERE id = ?
	`
	d := &domain.Deceased{}
	err := r.db.conn.QueryRowContext(ctx, query, id).Scan(
		&d.ID, &d.CreatorID, &d.Name, &d.Gender, &d.BirthDate, &d.DeathDate,
		&d.Bio, &d.AvatarURL, &d.Status, &d.CreatedAt, &d.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

// GetByCreatorID 根据创建者 ID 获取逝者列表
func (r *DeceasedRepo) GetByCreatorID(ctx context.Context, creatorID string) ([]*domain.Deceased, error) {
	query := `
		SELECT id, creator_id, name, gender, birth_date, death_date, bio, avatar_url, status, created_at, updated_at
		FROM deceased WHERE creator_id = ? ORDER BY created_at DESC
	`
	rows, err := r.db.conn.QueryContext(ctx, query, creatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deceasedList []*domain.Deceased
	for rows.Next() {
		d := &domain.Deceased{}
		err := rows.Scan(
			&d.ID, &d.CreatorID, &d.Name, &d.Gender, &d.BirthDate, &d.DeathDate,
			&d.Bio, &d.AvatarURL, &d.Status, &d.CreatedAt, &d.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		deceasedList = append(deceasedList, d)
	}
	return deceasedList, rows.Err()
}

// Update 更新逝者档案
func (r *DeceasedRepo) Update(ctx context.Context, deceased *domain.Deceased) error {
	deceased.UpdatedAt = time.Now()
	query := `
		UPDATE deceased SET name=?, gender=?, birth_date=?, death_date=?, bio=?, avatar_url=?, status=?, updated_at=?
		WHERE id=?
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		deceased.Name, deceased.Gender, deceased.BirthDate, deceased.DeathDate,
		deceased.Bio, deceased.AvatarURL, deceased.Status, deceased.UpdatedAt, deceased.ID,
	)
	return err
}
