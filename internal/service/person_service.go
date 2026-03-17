package service

import (
	"context"
	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/repository"
	"github.com/google/uuid"
	"time"
)

type PersonService struct {
	personRepo   repository.DigitalPersonRepo
	deceasedRepo repository.DeceasedRepo
	proofRepo    repository.DeathProofRepo
	memoryRepo   repository.MemoryRepo
	permission   *Permission
}

func NewPersonService(
	personRepo repository.DigitalPersonRepo,
	deceasedRepo repository.DeceasedRepo,
	proofRepo repository.DeathProofRepo,
	memoryRepo repository.MemoryRepo,
	permission *Permission,
) *PersonService {
	return &PersonService{
		personRepo:   personRepo,
		deceasedRepo: deceasedRepo,
		proofRepo:    proofRepo,
		memoryRepo:   memoryRepo,
		permission:   permission,
	}
}

type CreatePersonInput struct {
	DeceasedID    string
	Name          string
	AvatarURL     string
	VoiceModelID  string
	LoraModelID   string
	AccessMode    domain.AccessMode
	MemoryEvents  []MemoryEventInput
}

type MemoryEventInput struct {
	Event       string
	Description string
	OccurredAt  *time.Time
}

func (s *PersonService) Create(ctx context.Context, userID string, in CreatePersonInput) (*domain.DigitalPerson, error) {
	ok, err := s.permission.CanManageDeceased(ctx, userID, in.DeceasedID)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	// 身后创建需证明已通过（可选：MVP 可先不做强制）
	proof, _ := s.proofRepo.GetByDeceasedID(ctx, in.DeceasedID)
	if proof != nil && proof.Status != domain.ProofApproved {
		// 若已提交过证明但未审核，可允许先创建，上线后再强制
	}
	personID := uuid.New().String()
	memoryGraphID := "mem-" + personID
	p := &domain.DigitalPerson{
		ID:              personID,
		DeceasedID:      in.DeceasedID,
		Name:            in.Name,
		AvatarURL:       in.AvatarURL,
		VoiceModelID:    in.VoiceModelID,
		LoraModelID:     in.LoraModelID,
		MemoryGraphID:   memoryGraphID,
		AccessMode:      in.AccessMode,
		Status:          domain.PersonActive,
		CreatedByUserID: userID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if p.AccessMode == "" {
		p.AccessMode = domain.AccessInvite
	}
	if err := s.personRepo.Create(ctx, p); err != nil {
		return nil, err
	}
	for _, ev := range in.MemoryEvents {
		m := &domain.MemoryNode{
			ID:          uuid.New().String(),
			PersonID:     p.ID,
			Event:       ev.Event,
			Description: ev.Description,
			OccurredAt:  ev.OccurredAt,
			CreatedAt:   time.Now(),
		}
		_ = s.memoryRepo.Create(ctx, m)
	}
	return p, nil
}

func (s *PersonService) Get(ctx context.Context, userID, personID string) (*domain.DigitalPerson, error) {
	person, err := s.personRepo.GetByID(ctx, personID)
	if err != nil || person == nil {
		return nil, err
	}
	// 管理权限或对话权限至少有一个
	canManage, _ := s.permission.CanManagePerson(ctx, userID, personID)
	canChat, _ := s.permission.CanChatWithPerson(ctx, userID, personID)
	if !canManage && !canChat {
		return nil, ErrForbidden
	}
	return person, nil
}

func (s *PersonService) GetPublic(ctx context.Context, personID string) (*domain.DigitalPerson, error) {
	person, err := s.personRepo.GetByID(ctx, personID)
	if err != nil || person == nil {
		return nil, err
	}
	if person.AccessMode != domain.AccessPublic {
		return nil, ErrForbidden
	}
	return person, nil
}

func (s *PersonService) UpdateAccess(ctx context.Context, userID, personID string, mode domain.AccessMode) error {
	ok, err := s.permission.CanManagePerson(ctx, userID, personID)
	if err != nil || !ok {
		return ErrForbidden
	}
	person, err := s.personRepo.GetByID(ctx, personID)
	if err != nil || person == nil {
		return err
	}
	person.AccessMode = mode
	person.UpdatedAt = time.Now()
	return s.personRepo.Update(ctx, person)
}
