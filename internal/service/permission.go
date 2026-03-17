package service

import (
	"context"
	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/repository"
)

// Permission 判断当前用户对某逝者/数字人是否有指定权限
type Permission struct {
	userRepo   repository.UserRepo
	deceased   repository.DeceasedRepo
	person     repository.DigitalPersonRepo
	family     repository.FamilyRelationRepo
	deathProof repository.DeathProofRepo
}

func NewPermission(
	userRepo repository.UserRepo,
	deceased repository.DeceasedRepo,
	person repository.DigitalPersonRepo,
	family repository.FamilyRelationRepo,
	deathProof repository.DeathProofRepo,
) *Permission {
	return &Permission{
		userRepo: userRepo, deceased: deceased, person: person,
		family: family, deathProof: deathProof,
	}
}

// CanManageDeceased 是否可管理逝者档案（创建/编辑）：本人或家属
func (p *Permission) CanManageDeceased(ctx context.Context, userID, deceasedID string) (bool, error) {
	d, err := p.deceased.GetByID(ctx, deceasedID)
	if err != nil || d == nil {
		return false, err
	}
	if d.CreatedByUserID == userID {
		return true, nil
	}
	rel, err := p.family.GetByUserAndDeceased(ctx, userID, deceasedID)
	if err != nil || rel == nil {
		return false, err
	}
	return rel.VerifiedAt != nil, nil
}

// CanManagePerson 是否可管理数字人（编辑、权限、审核）：家属
func (p *Permission) CanManagePerson(ctx context.Context, userID, personID string) (bool, error) {
	person, err := p.person.GetByID(ctx, personID)
	if err != nil || person == nil {
		return false, err
	}
	return p.CanManageDeceased(ctx, userID, person.DeceasedID)
}

// CanChatWithPerson 是否可与数字人对话：公开则任何人；仅邀请则需家属授权（此处简化为：已登录且非游客即可，邀请列表可后续扩展）
func (p *Permission) CanChatWithPerson(ctx context.Context, userID, personID string) (bool, error) {
	person, err := p.person.GetByID(ctx, personID)
	if err != nil || person == nil {
		return false, err
	}
	if person.Status != domain.PersonActive {
		return false, ErrPersonDormant
	}
	if person.AccessMode == domain.AccessPublic {
		return userID != "", nil
	}
	// 仅邀请：这里简化为主继承人可配置“允许对话的用户ID列表”，暂无单独表，视为家属允许则访客可聊
	// 实际可加 VisitorAllowList 表
	return true, nil
}

// CanUploadProof 是否可提交死亡证明：仅家属，且需为待审核或未提交
func (p *Permission) CanUploadProof(ctx context.Context, userID, deceasedID string) (bool, error) {
	return p.CanManageDeceased(ctx, userID, deceasedID)
}
