package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// DigitalPersonRepo 数字人仓储
type DigitalPersonRepo struct {
	db *DB
}

// NewDigitalPersonRepo 创建数字人仓储
func NewDigitalPersonRepo(db *DB) *DigitalPersonRepo {
	return &DigitalPersonRepo{db: db}
}

// Create 创建数字人
func (r *DigitalPersonRepo) Create(ctx context.Context, person *domain.DigitalPerson) error {
	if person.ID == "" {
		person.ID = uuid.New().String()
	}
	now := time.Now()
	person.CreatedAt = now
	person.UpdatedAt = now

	query := `
		INSERT INTO digital_persons (id, deceased_id, name, description, access_mode, memory_events, personality, voice_model_url, avatar_model_url, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		person.ID, person.DeceasedID, person.Name, person.Description,
		person.AccessMode, person.MemoryEvents, person.Personality,
		person.VoiceModelURL, person.AvatarModelURL, person.Status,
		person.CreatedAt, person.UpdatedAt,
	)
	return err
}

// GetByID 根据 ID 获取数字人
func (r *DigitalPersonRepo) GetByID(ctx context.Context, id string) (*domain.DigitalPerson, error) {
	query := `
		SELECT id, deceased_id, name, description, access_mode, memory_events, personality, voice_model_url, avatar_model_url, status, created_at, updated_at
		FROM digital_persons WHERE id = ?
	`
	p := &domain.DigitalPerson{}
	err := r.db.conn.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.DeceasedID, &p.Name, &p.Description, &p.AccessMode,
		&p.MemoryEvents, &p.Personality, &p.VoiceModelURL, &p.AvatarModelURL,
		&p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// GetByDeceasedID 根据逝者 ID 获取数字人
func (r *DigitalPersonRepo) GetByDeceasedID(ctx context.Context, deceasedID string) ([]*domain.DigitalPerson, error) {
	query := `
		SELECT id, deceased_id, name, description, access_mode, memory_events, personality, voice_model_url, avatar_model_url, status, created_at, updated_at
		FROM digital_persons WHERE deceased_id = ? ORDER BY created_at DESC
	`
	rows, err := r.db.conn.QueryContext(ctx, query, deceasedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var persons []*domain.DigitalPerson
	for rows.Next() {
		p := &domain.DigitalPerson{}
		err := rows.Scan(
			&p.ID, &p.DeceasedID, &p.Name, &p.Description, &p.AccessMode,
			&p.MemoryEvents, &p.Personality, &p.VoiceModelURL, &p.AvatarModelURL,
			&p.Status, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		persons = append(persons, p)
	}
	return persons, rows.Err()
}

// Update 更新数字人
func (r *DigitalPersonRepo) Update(ctx context.Context, person *domain.DigitalPerson) error {
	person.UpdatedAt = time.Now()
	query := `
		UPDATE digital_persons SET name=?, description=?, access_mode=?, memory_events=?, personality=?, voice_model_url=?, avatar_model_url=?, status=?, updated_at=?
		WHERE id=?
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		person.Name, person.Description, person.AccessMode, person.MemoryEvents,
		person.Personality, person.VoiceModelURL, person.AvatarModelURL,
		person.Status, person.UpdatedAt, person.ID,
	)
	return err
}

// UpdateAccessMode 更新访问模式
func (r *DigitalPersonRepo) UpdateAccessMode(ctx context.Context, id, accessMode string) error {
	query := `UPDATE digital_persons SET access_mode=?, updated_at=? WHERE id=?`
	_, err := r.db.conn.ExecContext(ctx, query, accessMode, time.Now(), id)
	return err
}
