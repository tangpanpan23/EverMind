package repository

import (
	"context"
	"github.com/evermind/digital-tombstone/internal/domain"
)

// UserRepo 用户仓储
type UserRepo interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByOpenID(ctx context.Context, openID string) (*domain.User, error)
	Update(ctx context.Context, u *domain.User) error
}

// DeceasedRepo 逝者仓储
type DeceasedRepo interface {
	Create(ctx context.Context, d *domain.Deceased) error
	GetByID(ctx context.Context, id string) (*domain.Deceased, error)
	Update(ctx context.Context, d *domain.Deceased) error
}

// DeathProofRepo 死亡证明仓储
type DeathProofRepo interface {
	Create(ctx context.Context, p *domain.DeathProof) error
	GetByID(ctx context.Context, id string) (*domain.DeathProof, error)
	GetByDeceasedID(ctx context.Context, deceasedID string) (*domain.DeathProof, error)
	Update(ctx context.Context, p *domain.DeathProof) error
}

// FamilyRelationRepo 家属关系仓储
type FamilyRelationRepo interface {
	Create(ctx context.Context, r *domain.FamilyRelation) error
	GetByUserAndDeceased(ctx context.Context, userID, deceasedID string) (*domain.FamilyRelation, error)
	ListByDeceasedID(ctx context.Context, deceasedID string) ([]*domain.FamilyRelation, error)
}

// DigitalPersonRepo 数字人仓储
type DigitalPersonRepo interface {
	Create(ctx context.Context, p *domain.DigitalPerson) error
	GetByID(ctx context.Context, id string) (*domain.DigitalPerson, error)
	GetByDeceasedID(ctx context.Context, deceasedID string) (*domain.DigitalPerson, error)
	Update(ctx context.Context, p *domain.DigitalPerson) error
}

// MemoryRepo 记忆节点仓储
type MemoryRepo interface {
	Create(ctx context.Context, m *domain.MemoryNode) error
	ListByPersonID(ctx context.Context, personID string) ([]*domain.MemoryNode, error)
}

// ConversationRepo 对话仓储
type ConversationRepo interface {
	Create(ctx context.Context, c *domain.Conversation) error
	GetByID(ctx context.Context, id string) (*domain.Conversation, error)
	GetOrCreate(ctx context.Context, personID, visitorID string) (*domain.Conversation, error)
	ListMessages(ctx context.Context, conversationID string, limit int) ([]*domain.Message, error)
	AddMessage(ctx context.Context, m *domain.Message) error
}

// DailyQuotaRepo 每日额度仓储
type DailyQuotaRepo interface {
	GetOrCreate(ctx context.Context, userID, personID, date string, freeLimit int) (*domain.DailyQuota, error)
	IncrementUsed(ctx context.Context, userID, personID, date string) error
}

// ImportJobRepo 数据导入任务仓储
type ImportJobRepo interface {
	Create(ctx context.Context, j *domain.ImportJob) error
	GetByID(ctx context.Context, id string) (*domain.ImportJob, error)
	Update(ctx context.Context, j *domain.ImportJob) error
	ListByDeceasedID(ctx context.Context, deceasedID string) ([]*domain.ImportJob, error)
}

// OrderRepo 订单仓储
type OrderRepo interface {
	Create(ctx context.Context, o *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	Update(ctx context.Context, o *domain.Order) error
	ListPaidCreateFeeByUser(ctx context.Context, userID string) ([]*domain.Order, error)
}

// SubscriptionRepo 订阅仓储
type SubscriptionRepo interface {
	Create(ctx context.Context, s *domain.Subscription) error
	GetByPersonID(ctx context.Context, personID string) (*domain.Subscription, error)
	Update(ctx context.Context, s *domain.Subscription) error
}
