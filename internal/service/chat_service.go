package service

import (
	"context"
	"fmt"
	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/repository"
	"github.com/google/uuid"
	"time"
)

const DefaultFreeChatsPerDay = 3

type LLMProvider interface {
	Chat(ctx context.Context, systemPrompt string, history []MessagePair, userMessage string) (string, error)
}

type MessagePair struct {
	Role    string
	Content string
}

type ChatService struct {
	convRepo   repository.ConversationRepo
	personRepo repository.DigitalPersonRepo
	memoryRepo repository.MemoryRepo
	quotaRepo  repository.DailyQuotaRepo
	orderRepo  repository.OrderRepo
	permission *Permission
	llm        LLMProvider
}

func NewChatService(
	convRepo repository.ConversationRepo,
	personRepo repository.DigitalPersonRepo,
	memoryRepo repository.MemoryRepo,
	quotaRepo repository.DailyQuotaRepo,
	orderRepo repository.OrderRepo,
	permission *Permission,
	llm LLMProvider,
) *ChatService {
	return &ChatService{
		convRepo:   convRepo,
		personRepo: personRepo,
		memoryRepo: memoryRepo,
		quotaRepo:  quotaRepo,
		orderRepo:  orderRepo,
		permission: permission,
		llm:        llm,
	}
}

func (s *ChatService) SendMessage(ctx context.Context, userID, personID, content string) (*domain.Message, error) {
	canChat, err := s.permission.CanChatWithPerson(ctx, userID, personID)
	if err != nil || !canChat {
		return nil, ErrForbidden
	}
	person, err := s.personRepo.GetByID(ctx, personID)
	if err != nil || person == nil {
		return nil, err
	}
	date := time.Now().Format("2006-01-02")
	quota, err := s.quotaRepo.GetOrCreate(ctx, userID, personID, date, DefaultFreeChatsPerDay)
	if err != nil {
		return nil, err
	}
	allowed := quota.FreeLimit + quota.PaidTotal
	if quota.UsedCount >= allowed {
		return nil, ErrQuotaExceeded
	}
	conv, err := s.convRepo.GetOrCreate(ctx, personID, userID)
	if err != nil {
		return nil, err
	}
	history, err := s.convRepo.ListMessages(ctx, conv.ID, 20)
	if err != nil {
		return nil, err
	}
	memories, _ := s.memoryRepo.ListByPersonID(ctx, personID)
	systemPrompt := s.buildSystemPrompt(person, memories)
	var pairs []MessagePair
	for _, m := range history {
		pairs = append(pairs, MessagePair{Role: m.Role, Content: m.Content})
	}
	reply, err := s.llm.Chat(ctx, systemPrompt, pairs, content)
	if err != nil {
		return nil, err
	}
	userMsg := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: conv.ID,
		Role:           "user",
		Content:        content,
		CreatedAt:      time.Now(),
	}
	if err := s.convRepo.AddMessage(ctx, userMsg); err != nil {
		return nil, err
	}
	assistantMsg := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: conv.ID,
		Role:           "assistant",
		Content:        reply,
		CreatedAt:      time.Now(),
	}
	if err := s.convRepo.AddMessage(ctx, assistantMsg); err != nil {
		return nil, err
	}
	_ = s.quotaRepo.IncrementUsed(ctx, userID, personID, date)
	return assistantMsg, nil
}

func (s *ChatService) buildSystemPrompt(person *domain.DigitalPerson, memories []*domain.MemoryNode) string {
	prompt := fmt.Sprintf("你是「%s」的数字人。请基于逝者的性格与记忆，用温暖、克制的语气与亲友对话。回答需简短、自然，避免过度煽情或编造未发生过的事。\n", person.Name)
	if len(memories) > 0 {
		prompt += "\n部分记忆片段（可酌情在合适时机提及）：\n"
		for _, m := range memories {
			prompt += fmt.Sprintf("- %s：%s\n", m.Event, m.Description)
		}
	}
	prompt += "\n每次回复控制在 1～3 句话内。"
	return prompt
}

func (s *ChatService) GetQuota(ctx context.Context, userID, personID string) (*domain.DailyQuota, error) {
	date := time.Now().Format("2006-01-02")
	return s.quotaRepo.GetOrCreate(ctx, userID, personID, date, DefaultFreeChatsPerDay)
}

func (s *ChatService) ListHistory(ctx context.Context, userID, personID string, limit int) ([]*domain.Message, error) {
	canChat, err := s.permission.CanChatWithPerson(ctx, userID, personID)
	if err != nil || !canChat {
		return nil, ErrForbidden
	}
	conv, err := s.convRepo.GetOrCreate(ctx, personID, userID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	}
	return s.convRepo.ListMessages(ctx, conv.ID, limit)
}
