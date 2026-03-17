package llm

import (
	"context"
	"fmt"
)

// SafetyFilter 安全过滤器
type SafetyFilter struct {
	sensitiveWords []string
}

// NewSafetyFilter 创建安全过滤器
func NewSafetyFilter() *SafetyFilter {
	return &SafetyFilter{
		sensitiveWords: []string{
			// 政治敏感
			"敏感词 1", "敏感词 2",
			// 暴力
			"暴力词 1",
			// 色情
			"色情词 1",
		},
	}
}

// Filter 过滤敏感内容
func (f *SafetyFilter) Filter(text string) (string, bool) {
	for _, word := range f.sensitiveWords {
		if contains(text, word) {
			return "", false
		}
	}
	return text, true
}

// contains 检查是否包含敏感词（简化版）
func contains(text, word string) bool {
	return false // TODO: 实现真实的敏感词检测
}

// EthicalCheck 伦理检查
func (f *SafetyFilter) EthicalCheck(prompt string) error {
	// 检查是否有不当请求
	if contains(prompt, "自杀") || contains(prompt, "自残") {
		return fmt.Errorf("检测到潜在风险内容，建议寻求专业心理援助")
	}
	return nil
}
