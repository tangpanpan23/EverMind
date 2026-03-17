package service

import (
	"context"
	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/repository"
	"github.com/google/uuid"
	"time"
)

type DeceasedService struct {
	deceasedRepo   repository.DeceasedRepo
	proofRepo      repository.DeathProofRepo
	permission     *Permission
}

func NewDeceasedService(
	deceasedRepo repository.DeceasedRepo,
	proofRepo repository.DeathProofRepo,
	permission *Permission,
) *DeceasedService {
	return &DeceasedService{
		deceasedRepo: deceasedRepo,
		proofRepo:    proofRepo,
		permission:   permission,
	}
}

type CreateDeceasedInput struct {
	RealName  string
	BirthDate *time.Time
	DeathDate *time.Time
	Biography string
}

func (s *DeceasedService) Create(ctx context.Context, userID string, in CreateDeceasedInput) (*domain.Deceased, error) {
	d := &domain.Deceased{
		ID:              uuid.New().String(),
		RealName:        in.RealName,
		BirthDate:       in.BirthDate,
		DeathDate:       in.DeathDate,
		Biography:       in.Biography,
		CreatedByUserID: userID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if err := s.deceasedRepo.Create(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DeceasedService) Get(ctx context.Context, userID, deceasedID string) (*domain.Deceased, error) {
	ok, err := s.permission.CanManageDeceased(ctx, userID, deceasedID)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	return s.deceasedRepo.GetByID(ctx, deceasedID)
}

type SubmitProofInput struct {
	DeceasedID       string
	DeathCertURL     string
	RelationProofURL string
	ConsentDocURL    string
}

func (s *DeceasedService) SubmitProof(ctx context.Context, userID string, in SubmitProofInput) (*domain.DeathProof, error) {
	ok, err := s.permission.CanUploadProof(ctx, userID, in.DeceasedID)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	existing, _ := s.proofRepo.GetByDeceasedID(ctx, in.DeceasedID)
	if existing != nil && existing.Status == domain.ProofApproved {
		return existing, nil
	}
	p := &domain.DeathProof{
		ID:               uuid.New().String(),
		DeceasedID:       in.DeceasedID,
		DeathCertURL:     in.DeathCertURL,
		RelationProofURL: in.RelationProofURL,
		ConsentDocURL:    in.ConsentDocURL,
		Status:           domain.ProofPending,
		SubmittedByUserID: userID,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if existing != nil {
		p.ID = existing.ID
		p.CreatedAt = existing.CreatedAt
		if err := s.proofRepo.Update(ctx, p); err != nil {
			return nil, err
		}
	} else {
		if err := s.proofRepo.Create(ctx, p); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (s *DeceasedService) GetProof(ctx context.Context, userID, deceasedID string) (*domain.DeathProof, error) {
	ok, err := s.permission.CanManageDeceased(ctx, userID, deceasedID)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	return s.proofRepo.GetByDeceasedID(ctx, deceasedID)
}
