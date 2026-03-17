package memory

import (
	"context"
	"sync"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
)

type Store struct {
	mu           sync.RWMutex
	users        map[string]*domain.User
	deceased     map[string]*domain.Deceased
	deathProofs  map[string]*domain.DeathProof
	familyRels   map[string]*domain.FamilyRelation
	persons      map[string]*domain.DigitalPerson
	memories     map[string]*domain.MemoryNode
	conversations map[string]*domain.Conversation
	messages     map[string]*domain.Message
	dailyQuotas  map[string]*domain.DailyQuota
	importJobs   map[string]*domain.ImportJob
	orders       map[string]*domain.Order
	subscriptions map[string]*domain.Subscription

	openIDIndex map[string]string
	convIndex   map[string]string
}

func NewStore() *Store {
	return &Store{
		users:        make(map[string]*domain.User),
		deceased:     make(map[string]*domain.Deceased),
		deathProofs:  make(map[string]*domain.DeathProof),
		familyRels:   make(map[string]*domain.FamilyRelation),
		persons:      make(map[string]*domain.DigitalPerson),
		memories:     make(map[string]*domain.MemoryNode),
		conversations: make(map[string]*domain.Conversation),
		messages:     make(map[string]*domain.Message),
		dailyQuotas:  make(map[string]*domain.DailyQuota),
		importJobs:   make(map[string]*domain.ImportJob),
		orders:       make(map[string]*domain.Order),
		subscriptions: make(map[string]*domain.Subscription),
		openIDIndex:  make(map[string]string),
		convIndex:    make(map[string]string),
	}
}

func (s *Store) withRead(f func()) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f()
}

func (s *Store) withWrite(f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f()
}

// copyUser 返回副本，避免外部修改
func copyUser(u *domain.User) *domain.User {
	if u == nil {
		return nil
	}
	cp := *u
	return &cp
}

func copyDeceased(d *domain.Deceased) *domain.Deceased {
	if d == nil {
		return nil
	}
	cp := *d
	return &cp
}

func copyDeathProof(p *domain.DeathProof) *domain.DeathProof {
	if p == nil {
		return nil
	}
	cp := *p
	return &cp
}

func copyFamilyRelation(r *domain.FamilyRelation) *domain.FamilyRelation {
	if r == nil {
		return nil
	}
	cp := *r
	return &cp
}

func copyPerson(p *domain.DigitalPerson) *domain.DigitalPerson {
	if p == nil {
		return nil
	}
	cp := *p
	return &cp
}

func copyMemory(m *domain.MemoryNode) *domain.MemoryNode {
	if m == nil {
		return nil
	}
	cp := *m
	return &cp
}

func copyConversation(c *domain.Conversation) *domain.Conversation {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}

func copyMessage(m *domain.Message) *domain.Message {
	if m == nil {
		return nil
	}
	cp := *m
	return &cp
}

func copyDailyQuota(q *domain.DailyQuota) *domain.DailyQuota {
	if q == nil {
		return nil
	}
	cp := *q
	return &cp
}

func copyImportJob(j *domain.ImportJob) *domain.ImportJob {
	if j == nil {
		return nil
	}
	cp := *j
	return &cp
}

func copyOrder(o *domain.Order) *domain.Order {
	if o == nil {
		return nil
	}
	cp := *o
	return &cp
}

func copySubscription(s *domain.Subscription) *domain.Subscription {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}

// UserRepo
type UserRepo struct{ *Store }

func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
	_ = ctx
	r.withWrite(func() {
		cp := copyUser(u)
		r.users[u.ID] = cp
		if u.OpenID != "" {
			r.openIDIndex[u.OpenID] = u.ID
		}
	})
	return nil
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	_ = ctx
	var out *domain.User
	r.withRead(func() {
		out = copyUser(r.users[id])
	})
	return out, nil
}

func (r *UserRepo) GetByOpenID(ctx context.Context, openID string) (*domain.User, error) {
	_ = ctx
	var out *domain.User
	r.withRead(func() {
		id := r.openIDIndex[openID]
		if id != "" {
			out = copyUser(r.users[id])
		}
	})
	return out, nil
}

func (r *UserRepo) Update(ctx context.Context, u *domain.User) error {
	_ = ctx
	r.withWrite(func() {
		if old := r.users[u.ID]; old != nil {
			r.users[u.ID] = copyUser(u)
			if old.OpenID != u.OpenID && old.OpenID != "" {
				delete(r.openIDIndex, old.OpenID)
			}
			if u.OpenID != "" {
				r.openIDIndex[u.OpenID] = u.ID
			}
		}
	})
	return nil
}

// DeceasedRepo
type DeceasedRepo struct{ *Store }

func (r *DeceasedRepo) Create(ctx context.Context, d *domain.Deceased) error {
	_ = ctx
	r.withWrite(func() {
		r.deceased[d.ID] = copyDeceased(d)
	})
	return nil
}

func (r *DeceasedRepo) GetByID(ctx context.Context, id string) (*domain.Deceased, error) {
	_ = ctx
	var out *domain.Deceased
	r.withRead(func() {
		out = copyDeceased(r.deceased[id])
	})
	return out, nil
}

func (r *DeceasedRepo) Update(ctx context.Context, d *domain.Deceased) error {
	_ = ctx
	r.withWrite(func() {
		r.deceased[d.ID] = copyDeceased(d)
	})
	return nil
}

// DeathProofRepo
type DeathProofRepo struct{ *Store }

func (r *DeathProofRepo) Create(ctx context.Context, p *domain.DeathProof) error {
	_ = ctx
	r.withWrite(func() {
		r.deathProofs[p.ID] = copyDeathProof(p)
	})
	return nil
}

func (r *DeathProofRepo) GetByID(ctx context.Context, id string) (*domain.DeathProof, error) {
	_ = ctx
	var out *domain.DeathProof
	r.withRead(func() {
		out = copyDeathProof(r.deathProofs[id])
	})
	return out, nil
}

func (r *DeathProofRepo) GetByDeceasedID(ctx context.Context, deceasedID string) (*domain.DeathProof, error) {
	_ = ctx
	var out *domain.DeathProof
	r.withRead(func() {
		for _, p := range r.deathProofs {
			if p.DeceasedID == deceasedID {
				out = copyDeathProof(p)
				return
			}
		}
	})
	return out, nil
}

func (r *DeathProofRepo) Update(ctx context.Context, p *domain.DeathProof) error {
	_ = ctx
	r.withWrite(func() {
		r.deathProofs[p.ID] = copyDeathProof(p)
	})
	return nil
}

// FamilyRelationRepo
type FamilyRelationRepo struct{ *Store }

func (r *FamilyRelationRepo) Create(ctx context.Context, rel *domain.FamilyRelation) error {
	_ = ctx
	r.withWrite(func() {
		r.familyRels[rel.ID] = copyFamilyRelation(rel)
	})
	return nil
}

func (r *FamilyRelationRepo) GetByUserAndDeceased(ctx context.Context, userID, deceasedID string) (*domain.FamilyRelation, error) {
	_ = ctx
	var out *domain.FamilyRelation
	r.withRead(func() {
		for _, rel := range r.familyRels {
			if rel.UserID == userID && rel.DeceasedID == deceasedID {
				out = copyFamilyRelation(rel)
				return
			}
		}
	})
	return out, nil
}

func (r *FamilyRelationRepo) ListByDeceasedID(ctx context.Context, deceasedID string) ([]*domain.FamilyRelation, error) {
	_ = ctx
	var list []*domain.FamilyRelation
	r.withRead(func() {
		for _, rel := range r.familyRels {
			if rel.DeceasedID == deceasedID {
				list = append(list, copyFamilyRelation(rel))
			}
		}
	})
	return list, nil
}

// DigitalPersonRepo
type DigitalPersonRepo struct{ *Store }

func (r *DigitalPersonRepo) Create(ctx context.Context, p *domain.DigitalPerson) error {
	_ = ctx
	r.withWrite(func() {
		r.persons[p.ID] = copyPerson(p)
	})
	return nil
}

func (r *DigitalPersonRepo) GetByID(ctx context.Context, id string) (*domain.DigitalPerson, error) {
	_ = ctx
	var out *domain.DigitalPerson
	r.withRead(func() {
		out = copyPerson(r.persons[id])
	})
	return out, nil
}

func (r *DigitalPersonRepo) GetByDeceasedID(ctx context.Context, deceasedID string) (*domain.DigitalPerson, error) {
	_ = ctx
	var out *domain.DigitalPerson
	r.withRead(func() {
		for _, p := range r.persons {
			if p.DeceasedID == deceasedID {
				out = copyPerson(p)
				return
			}
		}
	})
	return out, nil
}

func (r *DigitalPersonRepo) Update(ctx context.Context, p *domain.DigitalPerson) error {
	_ = ctx
	r.withWrite(func() {
		r.persons[p.ID] = copyPerson(p)
	})
	return nil
}

// MemoryRepo
type MemoryRepo struct{ *Store }

func (r *MemoryRepo) Create(ctx context.Context, m *domain.MemoryNode) error {
	_ = ctx
	r.withWrite(func() {
		r.memories[m.ID] = copyMemory(m)
	})
	return nil
}

func (r *MemoryRepo) ListByPersonID(ctx context.Context, personID string) ([]*domain.MemoryNode, error) {
	_ = ctx
	var list []*domain.MemoryNode
	r.withRead(func() {
		for _, m := range r.memories {
			if m.PersonID == personID {
				list = append(list, copyMemory(m))
			}
		}
	})
	return list, nil
}

// ConversationRepo
type ConversationRepo struct{ *Store }

func convKey(personID, visitorID string) string {
	return personID + ":" + visitorID
}

func (r *ConversationRepo) Create(ctx context.Context, c *domain.Conversation) error {
	_ = ctx
	r.withWrite(func() {
		r.conversations[c.ID] = copyConversation(c)
		r.convIndex[convKey(c.PersonID, c.VisitorID)] = c.ID
	})
	return nil
}

func (r *ConversationRepo) GetByID(ctx context.Context, id string) (*domain.Conversation, error) {
	_ = ctx
	var out *domain.Conversation
	r.withRead(func() {
		out = copyConversation(r.conversations[id])
	})
	return out, nil
}

func (r *ConversationRepo) GetOrCreate(ctx context.Context, personID, visitorID string) (*domain.Conversation, error) {
	_ = ctx
	key := convKey(personID, visitorID)
	var conv *domain.Conversation
	r.withRead(func() {
		if id := r.convIndex[key]; id != "" {
			conv = copyConversation(r.conversations[id])
		}
	})
	if conv != nil {
		return conv, nil
	}
	conv = &domain.Conversation{
		ID:        personID + "-" + visitorID,
		PersonID:  personID,
		VisitorID: visitorID,
		CreatedAt: time.Now(),
	}
	r.withWrite(func() {
		if id := r.convIndex[key]; id != "" {
			conv = copyConversation(r.conversations[id])
			return
		}
		r.conversations[conv.ID] = copyConversation(conv)
		r.convIndex[key] = conv.ID
	})
	return conv, nil
}

// Message list: by conversation ID
func (r *ConversationRepo) ListMessages(ctx context.Context, conversationID string, limit int) ([]*domain.Message, error) {
	_ = ctx
	var list []*domain.Message
	r.withRead(func() {
		for _, m := range r.messages {
			if m.ConversationID == conversationID {
				list = append(list, copyMessage(m))
			}
		}
	})
	// 按时间正序，取最后 limit 条
	if len(list) > limit {
		list = list[len(list)-limit:]
	}
	return list, nil
}

func (r *ConversationRepo) AddMessage(ctx context.Context, m *domain.Message) error {
	_ = ctx
	r.withWrite(func() {
		r.messages[m.ID] = copyMessage(m)
	})
	return nil
}
