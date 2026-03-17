package llm

import (
	"context"
	"fmt"
)

// ModelType 模型类型
type ModelType string

const (
	// 通义千问系列
	ModelQwenTurbo      ModelType = "qwen-turbo"       // 通义千问 Turbo（速度快）
	ModelQwenPlus       ModelType = "qwen-plus"        // 通义千问 Plus（平衡）
	ModelQwenMax        ModelType = "qwen-max"         // 通义千问 Max（最强）
	ModelQwenMaxLong    ModelType = "qwen-max-long"    // 通义千问 Max 长文本
	
	// 智谱 GLM 系列
	ModelGLM3Turbo      ModelType = "glm-3-turbo"      // GLM-3 Turbo
	ModelGLM4           ModelType = "glm-4"            // GLM-4
	ModelGLM4Flash      ModelType = "glm-4-flash"      // GLM-4 Flash（快速）
	
	// OpenAI 系列
	ModelGPT35Turbo     ModelType = "gpt-3.5-turbo"    // GPT-3.5 Turbo
	ModelGPT4           ModelType = "gpt-4"            // GPT-4
	ModelGPT4Turbo      ModelType = "gpt-4-turbo"      // GPT-4 Turbo
	
	// 百度文心系列
	ModelERNIEBot       ModelType = "ernie-bot"        // 文心一言
	ModelERNIEBotTurbo  ModelType = "ernie-bot-turbo"  // 文心一言 Turbo
	
	// 腾讯混元系列
	ModelHunyuan        ModelType = "hunyuan"          // 腾讯混元
	
	// 本地模型
	ModelLlama3         ModelType = "llama-3"          // Llama 3（本地部署）
	ModelQwenLocal      ModelType = "qwen-local"       // 通义千问（本地部署）
	
	// 自定义模型
	ModelCustom         ModelType = "custom"           // 自定义模型
)

// ProviderType 提供商类型
type ProviderType string

const (
	ProviderAliyun   ProviderType = "aliyun"    // 阿里云（通义千问）
	ProviderZhipu    ProviderType = "zhipu"     // 智谱 AI
	ProviderOpenAI   ProviderType = "openai"    // OpenAI
	ProviderBaidu    ProviderType = "baidu"     // 百度
	ProviderTencent  ProviderType = "tencent"   // 腾讯
	ProviderLocal    ProviderType = "local"     // 本地部署
	ProviderCustom   ProviderType = "custom"    // 自定义
)

// ModelConfig 模型配置
type ModelConfig struct {
	Type       ModelType    `json:"type"`
	Provider   ProviderType `json:"provider"`
	BaseURL    string       `json:"base_url"`    // API 基础 URL
	APIKey     string       `json:"api_key"`     // API 密钥
	APISecret  string       `json:"api_secret"`  // API 密钥（部分提供商需要）
	Model      string       `json:"model"`       // 实际模型名称
	MaxTokens  int          `json:"max_tokens"`  // 最大 token 数
	Temperature float64     `json:"temperature"` // 温度（0-2）
	Timeout    int          `json:"timeout"`     // 超时时间（秒）
	
	// 额外配置
	Extra      map[string]interface{} `json:"extra"`
}

// LLMProvider LLM 提供商接口
type LLMProvider interface {
	// Chat 简单对话
	Chat(ctx context.Context, prompt string, memory []string) (string, error)
	
	// ChatWithSystem 带系统提示的对话
	ChatWithSystem(ctx context.Context, systemPrompt, userPrompt string, memory []string) (string, error)
	
	// ChatWithHistory 带对话历史的对话
	ChatWithHistory(ctx context.Context, systemPrompt string, messages []Message, memory []string) (string, error)
	
	// StreamChat 流式对话（可选实现）
	StreamChat(ctx context.Context, prompt string, memory []string, callback func(string)) error
	
	// GetModel 获取当前模型信息
	GetModel() ModelConfig
	
	// Close 关闭连接
	Close() error
}

// Message 对话消息
type Message struct {
	Role    string `json:"role"`     // system/user/assistant
	Content string `json:"content"`  // 消息内容
}

// ChatRequest 对话请求
type ChatRequest struct {
	Messages    []Message          `json:"messages"`     // 对话消息
	System      string             `json:"system"`       // 系统提示
	Memory      []string           `json:"memory"`       // 记忆片段
	Model       string             `json:"model"`        // 模型名称
	Temperature float64            `json:"temperature"`  // 温度
	MaxTokens   int                `json:"max_tokens"`   // 最大 token
	Stream      bool               `json:"stream"`       // 是否流式
	Extra       map[string]interface{} `json:"extra"`    // 额外参数
}

// ChatResponse 对话响应
type ChatResponse struct {
	Content   string `json:"content"`    // 回复内容
	Model     string `json:"model"`      // 使用的模型
	Usage     Usage  `json:"usage"`      // 使用情况
	ID        string `json:"id"`         // 响应 ID
	CreatedAt int64  `json:"created_at"` // 创建时间
}

// Usage Token 使用情况
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`      // 输入 token 数
	CompletionTokens int `json:"completion_tokens"`  // 输出 token 数
	TotalTokens      int `json:"total_tokens"`       // 总 token 数
}

// ProviderFactory Provider 工厂函数
type ProviderFactory func(config ModelConfig) (LLMProvider, error)

// Registry 提供商注册表
var Registry = make(map[ProviderType]ProviderFactory)

// Register 注册提供商
func Register(providerType ProviderType, factory ProviderFactory) {
	Registry[providerType] = factory
}

// NewProvider 创建 LLM Provider
func NewProvider(config ModelConfig) (LLMProvider, error) {
	factory, ok := Registry[config.Provider]
	if !ok {
		return nil, fmt.Errorf("unknown provider type: %s", config.Provider)
	}
	return factory(config)
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig(modelType ModelType) ModelConfig {
	switch modelType {
	// 通义千问
	case ModelQwenTurbo, ModelQwenPlus, ModelQwenMax, ModelQwenMaxLong:
		return ModelConfig{
			Type:       modelType,
			Provider:   ProviderAliyun,
			BaseURL:    "https://dashscope.aliyuncs.com/api/v1",
			Model:      string(modelType),
			MaxTokens:  2000,
			Temperature: 0.7,
			Timeout:    30,
		}
	
	// 智谱 GLM
	case ModelGLM3Turbo, ModelGLM4, ModelGLM4Flash:
		return ModelConfig{
			Type:       modelType,
			Provider:   ProviderZhipu,
			BaseURL:    "https://open.bigmodel.cn/api/paas/v4",
			Model:      string(modelType),
			MaxTokens:  2000,
			Temperature: 0.7,
			Timeout:    30,
		}
	
	// OpenAI
	case ModelGPT35Turbo, ModelGPT4, ModelGPT4Turbo:
		return ModelConfig{
			Type:       modelType,
			Provider:   ProviderOpenAI,
			BaseURL:    "https://api.openai.com/v1",
			Model:      string(modelType),
			MaxTokens:  2000,
			Temperature: 0.7,
			Timeout:    30,
		}
	
	// 默认配置
	default:
		return ModelConfig{
			Type:       modelType,
			Provider:   ProviderAliyun,
			BaseURL:    "https://dashscope.aliyuncs.com/api/v1",
			Model:      string(modelType),
			MaxTokens:  2000,
			Temperature: 0.7,
			Timeout:    30,
		}
	}
}
