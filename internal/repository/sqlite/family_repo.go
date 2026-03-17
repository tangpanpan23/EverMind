package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// FamilyRelationRepo 家庭关系仓储
type FamilyRelationRepo struct {
	db *DB
}

// NewFamilyRelationRepo 创建家庭关系仓储
func NewFamilyRelationRepo(db *DB) *FamilyRelationRepo {
	return &FamilyRelationRepo{db: db}
}

// Create 创建家庭关系
func (r *FamilyRelationRepo) Create(ctx context.Context, relation *domain.FamilyRelation) error {
	if relation.ID == "" {
		relation.ID = uuid.New().String()
	}
	now := time.Now()
	relation.CreatedAt = now

	query := `
		INSERT INTO family_relations (id, user_id, deceased_id, relation, is_primary, verified_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		relation.ID, relation.UserID, relation.DeceasedID, relation.Relation,
		relation.IsPrimary, relation.VerifiedAt, relation.CreatedAt,
	)
	return err
}

// GetByUser 获取用户的家庭关系
func (r *FamilyRelationRepo) GetByUser(ctx context.Context, userID string) ([]*domain.FamilyRelation, error) {
	query := `
		SELECT id, user_id, deceased_id, relation, is_primary, verified_at, created_at
		FROM family_relations WHERE user_id = ?
	`
	rows, err := r.db.conn.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var relations []*domain.FamilyRelation
	for rows.Next() {
		fr := &domain.FamilyRelation{}
		err := rows.Scan(&fr.ID, &fr.UserID, &fr.DeceasedID, &fr.Relation, &fr.IsPrimary, &fr.VerifiedAt, &fr.CreatedAt)
		if err != nil {
			return nil, err
		}
		relations = append(relations, fr)
	}
	return relations, rows.Err()
}

// GetByDeceased 获取逝者的家庭关系
func (r *FamilyRelationRepo) GetByDeceased(ctx context.Context, deceasedID string) ([]*domain.FamilyRelation, error) {
	query := `
		SELECT id, user_id, deceased_id, relation, is_primary, verified_at, created_at
		FROM family_relations WHERE deceased_id = ?
	`
	rows, err := r.db.conn.QueryContext(ctx, query, deceasedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var relations []*domain.FamilyRelation
	for rows.Next() {
		fr := &domain.FamilyRelation{}
		err := rows.Scan(&fr.ID, &fr.UserID, &fr.DeceasedID, &fr.Relation, &fr.IsPrimary, &fr.VerifiedAt, &fr.CreatedAt)
		if err != nil {
			return nil, err
		}
		relations = append(relations, fr)
	}
	return relations, rows.Err()
}

// Verify 验证家庭关系
func (r *FamilyRelationRepo) Verify(ctx context.Context, id string) error {
	query := `UPDATE family_relations SET verified_at = ? WHERE id = ?`
	_, err := r.db.conn.ExecContext(ctx, query, time.Now(), id)
	return err
}
