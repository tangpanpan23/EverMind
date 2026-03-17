package llm

import (
	"context"
	"strings"

	"github.com/evermind/digital-tombstone/internal/service"
)

// MockProvider 用于本地开发，返回固定格式回复
type MockProvider struct{}

func (m *MockProvider) Chat(ctx context.Context, systemPrompt string, history []service.MessagePair, userMessage string) (string, error) {
	_ = systemPrompt
	_ = history
	if userMessage == "" {
		return "你好，我在。有什么想和我说的吗？", nil
	}
	if strings.Contains(userMessage, "？") || strings.Contains(userMessage, "?") {
		return "谢谢你还记得我。这些事留在我心里，也会一直陪着你。", nil
	}
	return "嗯，我听着呢。你慢慢说。", nil
}
