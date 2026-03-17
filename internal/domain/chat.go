package domain

import "time"

// Conversation 单次对话会话
type Conversation struct {
	ID         string    `json:"id"`
	PersonID   string    `json:"person_id"`
	VisitorID  string    `json:"visitor_id"`  // 亲友用户ID
	CreatedAt  time.Time `json:"created_at"`
}

// Message 一条消息
type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Role           string    `json:"role"`   // "user" | "assistant"
	Content        string    `json:"content"`
	AudioURL       string    `json:"audio_url,omitempty"` // 语音消息 URL
	CreatedAt      time.Time `json:"created_at"`
}

// DailyQuota 每日对话额度（免费3次，超出需付费）
type DailyQuota struct {
	UserID     string    `json:"user_id"`
	PersonID   string    `json:"person_id"`
	Date       string    `json:"date"`       // YYYY-MM-DD
	UsedCount  int       `json:"used_count"`
	FreeLimit  int       `json:"free_limit"` // 默认 3
	PaidTotal  int       `json:"paid_total"` // 已购买的额外次数
	UpdatedAt  time.Time `json:"updated_at"`
}
