package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func init() {
	Register(ProviderAliyun, NewQwenProvider)
}

// qwenProvider 通义千问实现
type qwenProvider struct {
	config  ModelConfig
	client  *http.Client
}

// NewQwenProvider 创建通义千问提供商
func NewQwenProvider(config ModelConfig) (LLMProvider, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("api_key is required for Aliyun Qwen")
	}
	
	return &qwenProvider{
		config: config,
		client: &http.Client{
			Timeout: time.Duration(config.Timeout) * time.Second,
		},
	}, nil
}

// Chat 简单对话
func (p *qwenProvider) Chat(ctx context.Context, prompt string, memory []string) (string, error) {
	systemPrompt := "你是一个温暖、善解人意的数字人助手，基于逝者生前的数据生成回复。"
	return p.ChatWithSystem(ctx, systemPrompt, prompt, memory)
}

// ChatWithSystem 带系统提示的对话
func (p *qwenProvider) ChatWithSystem(ctx context.Context, systemPrompt, userPrompt string, memory []string) (string, error) {
	messages := []Message{
		{Role: "user", Content: userPrompt},
	}
	return p.ChatWithHistory(ctx, systemPrompt, messages, memory)
}

// ChatWithHistory 带对话历史的对话
func (p *qwenProvider) ChatWithHistory(ctx context.Context, systemPrompt string, messages []Message, memory []string) (string, error) {
	// 构建完整的消息列表
	var allMessages []map[string]interface{}
	
	// 系统提示
	if systemPrompt != "" {
		allMessages = append(allMessages, map[string]interface{}{
			"role":    "system",
			"content": systemPrompt,
		})
	}
	
	// 记忆片段
	if len(memory) > 0 {
		memoryContent := "逝者生前的重要记忆：\n"
		for i, m := range memory {
			memoryContent += fmt.Sprintf("%d. %s\n", i+1, m)
		}
		allMessages = append(allMessages, map[string]interface{}{
			"role":    "system",
			"content": memoryContent,
		})
	}
	
	// 对话历史
	for _, msg := range messages {
		allMessages = append(allMessages, map[string]interface{}{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}
	
	// 构建请求体
	reqBody := map[string]interface{}{
		"model": p.config.Model,
		"input": map[string]interface{}{
			"messages": allMessages,
		},
		"parameters": map[string]interface{}{
			"max_tokens":  p.config.MaxTokens,
			"temperature": p.config.Temperature,
		},
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}
	
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", p.config.BaseURL+"/services/aigc/text-generation/generation", bytes.NewReader(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	
	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	
	// 发送请求
	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	
	// 解析响应
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}
	
	// 检查错误
	if code, ok := result["code"].(string); ok && code != "" {
		message, _ := result["message"].(string)
		return "", fmt.Errorf("api error: %s - %s", code, message)
	}
	
	// 提取回复内容
	output, ok := result["output"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid output format")
	}
	
	choices, ok := output["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}
	
	choice, ok := choices[0].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid choice format")
	}
	
	message, ok := choice["message"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid message format")
	}
	
	content, ok := message["content"].(string)
	if !ok {
		return "", fmt.Errorf("invalid content")
	}
	
	return content, nil
}

// StreamChat 流式对话（暂未实现）
func (p *qwenProvider) StreamChat(ctx context.Context, prompt string, memory []string, callback func(string)) error {
	return fmt.Errorf("stream chat not implemented yet")
}

// GetModel 获取当前模型信息
func (p *qwenProvider) GetModel() ModelConfig {
	return p.config
}

// Close 关闭连接
func (p *qwenProvider) Close() error {
	return nil
}

// buildPrompt 构建完整的 Prompt（备用方案）
func (p *qwenProvider) buildPrompt(systemPrompt, userPrompt string, memory []string) string {
	var sb strings.Builder
	
	sb.WriteString(systemPrompt)
	sb.WriteString("\n\n")
	
	if len(memory) > 0 {
		sb.WriteString("【逝者生前的重要记忆】\n")
		for i, m := range memory {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, m))
		}
		sb.WriteString("\n")
	}
	
	sb.WriteString("【对话】\n")
	sb.WriteString("用户：")
	sb.WriteString(userPrompt)
	sb.WriteString("\n数字人：")
	
	return sb.String()
}
