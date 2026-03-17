package domain

import "time"

// DataType 采集数据类型
type DataType string

const (
	DataTypeText     DataType = "text"     // 聊天记录
	DataTypeVoice    DataType = "voice"   // 语音
	DataTypePhoto    DataType = "photo"   // 照片
	DataTypeVideo    DataType = "video"   // 视频
	DataTypeQA       DataType = "qa"      // 个人问答
)

// ImportJob 数据导入任务
type ImportJob struct {
	ID           string       `json:"id"`
	DeceasedID   string       `json:"deceased_id"`
	DataType     DataType     `json:"data_type"`
	FileURL      string       `json:"file_url,omitempty"`
	ExtraPayload string       `json:"extra_payload,omitempty"` // JSON，如 QA 列表
	Status       ImportStatus `json:"status"`
	CreatedBy    string       `json:"created_by"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// ImportStatus 导入状态
type ImportStatus string

const (
	ImportPending   ImportStatus = "pending"
	ImportProcessing ImportStatus = "processing"
	ImportDone      ImportStatus = "done"
	ImportFailed    ImportStatus = "failed"
)
