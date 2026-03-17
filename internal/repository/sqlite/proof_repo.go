package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/google/uuid"
)

// DeathProofRepo 死亡证明仓储
type DeathProofRepo struct {
	db *DB
}

// NewDeathProofRepo 创建死亡证明仓储
func NewDeathProofRepo(db *DB) *DeathProofRepo {
	return &DeathProofRepo{db: db}
}

// Create 创建死亡证明
func (r *DeathProofRepo) Create(ctx context.Context, proof *domain.DeathProof) error {
	if proof.ID == "" {
		proof.ID = uuid.New().String()
	}
	now := time.Now()
	proof.CreatedAt = now

	query := `
		INSERT INTO death_proofs (id, deceased_id, death_cert_url, relation_proof_url, consent_letter_url, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.conn.ExecContext(ctx, query,
		proof.ID, proof.DeceasedID, proof.DeathCertURL, proof.RelationProofURL,
		proof.ConsentLetterURL, proof.Status, proof.CreatedAt,
	)
	return err
}

// GetByDeceasedID 根据逝者 ID 获取证明
func (r *DeathProofRepo) GetByDeceasedID(ctx context.Context, deceasedID string) (*domain.DeathProof, error) {
	query := `
		SELECT id, deceased_id, death_cert_url, relation_proof_url, consent_letter_url, status, rejected_reason, reviewed_at, reviewer_id, created_at
		FROM death_proofs WHERE deceased_id = ?
	`
	p := &domain.DeathProof{}
	err := r.db.conn.QueryRowContext(ctx, query, deceasedID).Scan(
		&p.ID, &p.DeceasedID, &p.DeathCertURL, &p.RelationProofURL, &p.ConsentLetterURL,
		&p.Status, &p.RejectedReason, &p.ReviewedAt, &p.ReviewerID, &p.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// UpdateStatus 更新审核状态
func (r *DeathProofRepo) UpdateStatus(ctx context.Context, id, status, rejectedReason, reviewerID string) error {
	query := `UPDATE death_proofs SET status = ?, rejected_reason = ?, reviewed_at = ?, reviewer_id = ? WHERE id = ?`
	var reviewedAt interface{}
	if status != "pending" {
		reviewedAt = time.Now()
	}
	_, err := r.db.conn.ExecContext(ctx, query, status, rejectedReason, reviewedAt, reviewerID, id)
	return err
}
