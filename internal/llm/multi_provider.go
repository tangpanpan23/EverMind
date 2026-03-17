package llm

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// MultiProvider 多 Provider 管理器
type MultiProvider struct {
	providers map[string]LLMProvider
	defaultID string
}

// NewMultiProvider 创建多 Provider 管理器
func NewMultiProvider() *MultiProvider {
	return &MultiProvider{
		providers: make(map[string]LLMProvider),
		defaultID: "default",
	}
}

// AddProvider 添加 Provider
func (mp *MultiProvider) AddProvider(id string, provider LLMProvider) {
	mp.providers[id] = provider
}

// SetDefault 设置默认 Provider
func (mp *MultiProvider) SetDefault(id string) {
	if _, ok := mp.providers[id]; ok {
		mp.defaultID = id
	}
}

// GetProvider 获取 Provider
func (mp *MultiProvider) GetProvider(id string) (LLMProvider, error) {
	provider, ok := mp.providers[id]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", id)
	}
	return provider, nil
}

// GetDefault 获取默认 Provider
func (mp *MultiProvider) GetDefault() (LLMProvider, error) {
	return mp.GetProvider(mp.defaultID)
}

// Chat 使用默认 Provider 对话
func (mp *MultiProvider) Chat(ctx context.Context, prompt string, memory []string) (string, error) {
	provider, err := mp.GetDefault()
	if err != nil {
		return "", err
	}
	return provider.Chat(ctx, prompt, memory)
}

// ChatWithProvider 使用指定 Provider 对话
func (mp *MultiProvider) ChatWithProvider(ctx context.Context, providerID, prompt string, memory []string) (string, error) {
	provider, err := mp.GetProvider(providerID)
	if err != nil {
		return "", err
	}
	return provider.Chat(ctx, prompt, memory)
}

// ChatWithSystem 使用默认 Provider 对话（带系统提示）
func (mp *MultiProvider) ChatWithSystem(ctx context.Context, systemPrompt, userPrompt string, memory []string) (string, error) {
	provider, err := mp.GetDefault()
	if err != nil {
		return "", err
	}
	return provider.ChatWithSystem(ctx, systemPrompt, userPrompt, memory)
}

// Close 关闭所有 Provider
func (mp *MultiProvider) Close() error {
	for _, provider := range mp.providers {
		provider.Close()
	}
	return nil
}

// LoadFromEnv 从环境变量加载配置
func LoadFromEnv() (*MultiProvider, error) {
	mp := NewMultiProvider()
	
	// 阿里云通义千问
	if apiKey := os.Getenv("ALIYUN_API_KEY"); apiKey != "" {
		model := os.Getenv("ALIYUN_MODEL")
		if model == "" {
			model = "qwen-plus"
		}
		
		config := GetDefaultConfig(ModelType(model))
		config.APIKey = apiKey
		
		provider, err := NewProvider(config)
		if err != nil {
			return nil, fmt.Errorf("failed to create Aliyun provider: %w", err)
		}
		
		mp.AddProvider("aliyun", provider)
	}
	
	// 智谱 AI
	if apiKey := os.Getenv("ZHIPU_API_KEY"); apiKey != "" {
		model := os.Getenv("ZHIPU_MODEL")
		if model == "" {
			model = "glm-4"
		}
		
		config := GetDefaultConfig(ModelType(model))
		config.APIKey = apiKey
		
		provider, err := NewProvider(config)
		if err != nil {
			return nil, fmt.Errorf("failed to create Zhipu provider: %w", err)
		}
		
		mp.AddProvider("zhipu", provider)
	}
	
	// OpenAI
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		model := os.Getenv("OPENAI_MODEL")
		if model == "" {
			model = "gpt-3.5-turbo"
		}
		
		baseURL := os.Getenv("OPENAI_BASE_URL")
		
		config := GetDefaultConfig(ModelType(model))
		config.APIKey = apiKey
		if baseURL != "" {
			config.BaseURL = baseURL
		}
		
		provider, err := NewProvider(config)
		if err != nil {
			return nil, fmt.Errorf("failed to create OpenAI provider: %w", err)
		}
		
		mp.AddProvider("openai", provider)
	}
	
	// 设置默认 Provider
	defaultProvider := os.Getenv("LLM_DEFAULT_PROVIDER")
	if defaultProvider == "" {
		defaultProvider = "aliyun"
	}
	
	if _, ok := mp.providers[defaultProvider]; ok {
		mp.SetDefault(defaultProvider)
	} else if len(mp.providers) > 0 {
		// 如果没有配置默认，使用第一个
		for id := range mp.providers {
			mp.SetDefault(id)
			break
		}
	}
	
	return mp, nil
}

// CreateProvider 创建单个 Provider（快捷方式）
func CreateProvider(providerType, apiKey, model string) (LLMProvider, error) {
	config := GetDefaultConfig(ModelType(model))
	config.APIKey = apiKey
	config.Provider = ProviderType(providerType)
	
	return NewProvider(config)
}

// SimpleChat 简单对话（快捷方式）
func SimpleChat(ctx context.Context, providerType, apiKey, model, prompt string, memory []string) (string, error) {
	provider, err := CreateProvider(providerType, apiKey, model)
	if err != nil {
		return "", err
	}
	defer provider.Close()
	
	return provider.Chat(ctx, prompt, memory)
}

// DetectProviderType 根据模型名称检测提供商类型
func DetectProviderType(model string) ProviderType {
	model = strings.ToLower(model)
	
	if strings.Contains(model, "qwen") {
		return ProviderAliyun
	}
	if strings.Contains(model, "glm") {
		return ProviderZhipu
	}
	if strings.Contains(model, "gpt") {
		return ProviderOpenAI
	}
	if strings.Contains(model, "ernie") {
		return ProviderBaidu
	}
	if strings.Contains(model, "hunyuan") {
		return ProviderTencent
	}
	if strings.Contains(model, "llama") {
		return ProviderLocal
	}
	
	return ProviderAliyun // 默认阿里云
}
