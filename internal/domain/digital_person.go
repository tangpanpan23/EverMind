package domain

import "time"

// DigitalPerson 数字人（形象+声音+语言风格关联）
type DigitalPerson struct {
	ID              string     `json:"id"`
	DeceasedID      string     `json:"deceased_id"`
	Name            string     `json:"name"`             // 展示名
	AvatarURL       string     `json:"avatar_url"`      // 形象图
	VoiceModelID    string     `json:"voice_model_id"`   // 声音克隆模型ID，可选
	LoraModelID     string    `json:"lora_model_id"`     // 语言风格 LoRA，可选
	MemoryGraphID   string    `json:"memory_graph_id"`   // 记忆图谱ID
	AccessMode      AccessMode `json:"access_mode"`      // 公开 / 仅邀请
	Status          PersonStatus `json:"status"`         // 正常 / 休眠（欠费）
	CreatedByUserID string     `json:"created_by_user_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// AccessMode 访问模式
type AccessMode string

const (
	AccessPublic   AccessMode = "public"   // 公开
	AccessInvite   AccessMode = "invite"   // 仅限邀请
)

// PersonStatus 数字人状态
type PersonStatus string

const (
	PersonActive   PersonStatus = "active"   // 正常
	PersonDormant  PersonStatus = "dormant"  // 休眠（欠费）
)

// MemoryNode 记忆图谱节点（人生重要事件）
type MemoryNode struct {
	ID          string    `json:"id"`
	PersonID    string    `json:"person_id"`
	Event       string    `json:"event"`    // 如：毕业、结婚、子女出生
	Description string    `json:"description"`
	OccurredAt  *time.Time `json:"occurred_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
