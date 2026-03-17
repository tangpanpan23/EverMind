package llm

import (
	"context"
	"strings"
	"text/template"
)

// PromptTemplate Prompt 模板
type PromptTemplate struct {
	tmpl *template.Template
}

// NewPromptTemplate 创建 Prompt 模板
func NewPromptTemplate() *PromptTemplate {
	tmplStr := `
你是一个数字人助手，基于逝者生前的数据生成回复。

【逝者人设】
{{.Personality}}

【重要记忆】
{{range .Memories}}
- {{.}}
{{end}}

【对话历史】
{{range .History}}
- {{.}}
{{end}}

【回复要求】
1. 使用逝者的语言风格和口吻
2. 体现逝者的性格特点
3. 适当引用记忆中的内容
4. 保持温暖、善解人意的态度
5. 避免敏感话题

用户：{{.UserInput}}
数字人：
`
	tmpl := template.Must(template.New("chat").Parse(tmplStr))
	return &PromptTemplate{tmpl: tmpl}
}

// ChatInput 对话输入
type ChatInput struct {
	Personality string
	Memories    []string
	History     []string
	UserInput   string
}

// Build 构建完整的 Prompt
func (p *PromptTemplate) Build(input ChatInput) (string, error) {
	var sb strings.Builder
	err := p.tmpl.Execute(&sb, input)
	if err != nil {
		return "", err
	}
	return sb.String(), nil
}

// DefaultPersonality 默认人设模板
const DefaultPersonality = `
- 温暖、善解人意
- 说话温和，善于倾听
- 偶尔会引用过去的回忆
- 关心家人和朋友
`
