# LLM 配置指南

## 📋 支持的模型提供商

### 1. 阿里云 - 通义千问系列

| 模型 | 说明 | 价格 |
|------|------|------|
| qwen-turbo | 速度快，适合简单对话 | ¥0.002/1K tokens |
| qwen-plus | 平衡性能和价格 | ¥0.004/1K tokens |
| qwen-max | 最强性能 | ¥0.012/1K tokens |
| qwen-max-long | 长文本支持 | ¥0.012/1K tokens |

**申请步骤**:
1. 访问 https://dashscope.console.aliyun.com/
2. 注册/登录阿里云账号
3. 开通 DashScope 服务
4. 创建 API Key
5. 实名认证（必需）

**配置方式**:
```bash
export ALIYUN_API_KEY="sk-xxxxx"
export ALIYUN_MODEL="qwen-plus"
export LLM_DEFAULT_PROVIDER="aliyun"
```

---

### 2. 智谱 AI - GLM 系列

| 模型 | 说明 | 价格 |
|------|------|------|
| glm-3-turbo | 快速响应 | ¥0.005/1K tokens |
| glm-4 | 高性能 | ¥0.1/1K tokens |
| glm-4-flash | 极速版 | ¥0.001/1K tokens |

**申请步骤**:
1. 访问 https://open.bigmodel.cn/
2. 注册/登录账号
3. 创建 API Key
4. 实名认证

**配置方式**:
```bash
export ZHIPU_API_KEY="xxxxx.xxx"
export ZHIPU_MODEL="glm-4"
export LLM_DEFAULT_PROVIDER="zhipu"
```

---

### 3. OpenAI - GPT 系列

| 模型 | 说明 | 价格 |
|------|------|------|
| gpt-3.5-turbo | 性价比高 | $0.002/1K tokens |
| gpt-4 | 最强性能 | $0.03/1K tokens |
| gpt-4-turbo | 新版本 | $0.01/1K tokens |

**申请步骤**:
1. 访问 https://platform.openai.com/
2. 注册账号（需要海外手机号）
3. 充值（至少$5）
4. 创建 API Key

**配置方式**:
```bash
export OPENAI_API_KEY="sk-xxxxx"
export OPENAI_MODEL="gpt-3.5-turbo"
export OPENAI_BASE_URL="https://api.openai.com/v1"  # 或使用代理
export LLM_DEFAULT_PROVIDER="openai"
```

---

## 🔧 配置方式

### 方式 1：环境变量（推荐）

```bash
# .env 文件
ALIYUN_API_KEY=sk-xxxxx
ALIYUN_MODEL=qwen-plus
LLM_DEFAULT_PROVIDER=aliyun

# 加载环境变量
source .env
```

### 方式 2：配置文件

创建 `config/llm.yaml`:
```yaml
providers:
  aliyun:
    api_key: sk-xxxxx
    model: qwen-plus
    base_url: https://dashscope.aliyuncs.com/api/v1
    max_tokens: 2000
    temperature: 0.7
    timeout: 30
  
  zhipu:
    api_key: xxxxx.xxx
    model: glm-4
    base_url: https://open.bigmodel.cn/api/paas/v4
  
  openai:
    api_key: sk-xxxxx
    model: gpt-3.5-turbo
    base_url: https://api.openai.com/v1

default_provider: aliyun
```

### 方式 3：代码配置

```go
import "github.com/evermind/digital-tombstone/internal/llm"

// 创建 Provider
config := llm.ModelConfig{
    Type:       llm.ModelQwenPlus,
    Provider:   llm.ProviderAliyun,
    BaseURL:    "https://dashscope.aliyuncs.com/api/v1",
    APIKey:     "sk-xxxxx",
    Model:      "qwen-plus",
    MaxTokens:  2000,
    Temperature: 0.7,
    Timeout:    30,
}

provider, err := llm.NewProvider(config)
if err != nil {
    log.Fatal(err)
}
defer provider.Close()

// 对话
reply, err := provider.Chat(ctx, "你好", []string{"记忆 1", "记忆 2"})
```

---

## 🎯 多 Provider 管理

### 使用 MultiProvider

```go
import "github.com/evermind/digital-tombstone/internal/llm"

// 从环境变量加载
mp, err := llm.LoadFromEnv()
if err != nil {
    log.Fatal(err)
}
defer mp.Close()

// 使用默认 Provider
reply, err := mp.Chat(ctx, "你好", []string{"记忆 1"})

// 使用指定 Provider
reply, err := mp.ChatWithProvider(ctx, "zhipu", "你好", []string{"记忆 1"})
```

### 自动故障转移

```go
// 配置多个 Provider，自动故障转移
providers := []string{"aliyun", "zhipu", "openai"}

for _, providerID := range providers {
    reply, err := mp.ChatWithProvider(ctx, providerID, prompt, memory)
    if err == nil {
        // 成功
        break
    }
    // 失败，尝试下一个
}
```

---

## 💰 成本优化

### 1. 选择合适的模型

| 场景 | 推荐模型 | 原因 |
|------|----------|------|
| 日常对话 | qwen-turbo / glm-4-flash | 速度快，成本低 |
| 情感陪伴 | qwen-plus / glm-4 | 平衡性能和成本 |
| 重要场景 | qwen-max / gpt-4 | 最佳质量 |

### 2. 缓存策略

```go
// 相同输入使用缓存
cacheKey := fmt.Sprintf("%s_%s", prompt, strings.Join(memory, "_"))
if cached, ok := cache.Get(cacheKey); ok {
    return cached, nil
}

// 调用 API
reply, err := provider.Chat(ctx, prompt, memory)
if err == nil {
    cache.Set(cacheKey, reply, time.Hour)
}
```

### 3. 限流控制

```go
// 每日预算控制
dailyBudget := 10.0 // 10 元/天
currentCost := getDailyCost()

if currentCost >= dailyBudget {
    return "", fmt.Errorf("daily budget exceeded")
}
```

---

## 🔒 安全建议

### 1. API Key 管理

- ✅ 使用环境变量存储
- ✅ 不要提交到代码仓库
- ✅ 定期轮换
- ✅ 设置使用限额

### 2. 请求限制

```go
// Rate Limiter
limiter := rate.NewLimiter(rate.Every(time.Minute), 10) // 10 次/分钟

limiter.Wait(ctx)
reply, err := provider.Chat(ctx, prompt, memory)
```

### 3. 内容审核

```go
// 敏感词过滤
safetyFilter := llm.NewSafetyFilter()

filtered, ok := safetyFilter.Filter(prompt)
if !ok {
    return "", fmt.Errorf("content contains sensitive words")
}

// 伦理检查
if err := safetyFilter.EthicalCheck(prompt); err != nil {
    return "", err
}
```

---

## 📊 监控指标

### 1. 性能监控

```go
start := time.Now()
reply, err := provider.Chat(ctx, prompt, memory)
duration := time.Since(start)

// 记录指标
metrics.ChatDuration.Observe(duration.Seconds())
metrics.ChatErrors.Add(err)
```

### 2. 成本监控

```go
// 记录 Token 使用
metrics.TokensUsed.WithLabelValues("prompt").Add(usage.PromptTokens)
metrics.TokensUsed.WithLabelValues("completion").Add(usage.CompletionTokens)

// 计算成本
cost := calculateCost(usage, model)
metrics.Cost.Add(cost)
```

---

## 🛠️ 故障排查

### 常见问题

**1. API Key 无效**
```
error: api error: InvalidApiKey
```
解决：检查 API Key 是否正确，是否已激活

**2. 余额不足**
```
error: api error: InsufficientBalance
```
解决：充值账户

**3. 速率限制**
```
error: api error: RateLimitExceeded
```
解决：降低请求频率，或申请提高限额

**4. 网络超时**
```
error: failed to send request: context deadline exceeded
```
解决：增加超时时间，检查网络连接

---

## 📝 最佳实践

### 1. 初始化

```go
// 在 main.go 中
var llmProvider llm.LLMProvider

func init() {
    var err error
    llmProvider, err = llm.LoadFromEnv()
    if err != nil {
        log.Printf("Warning: Failed to load LLM provider: %v", err)
        // 使用 Mock Provider
        llmProvider = &llm.MockProvider{}
    }
}
```

### 2. 对话服务

```go
// internal/service/chat_service.go
func (s *ChatService) Chat(ctx context.Context, personID, userID, content string) (string, error) {
    // 获取数字人信息
    person, err := s.personRepo.GetByID(ctx, personID)
    if err != nil {
        return "", err
    }
    
    // 获取记忆
    memories, err := s.memoryRepo.GetByPersonID(ctx, personID)
    if err != nil {
        return "", err
    }
    
    // 构建记忆列表
    var memoryTexts []string
    for _, m := range memories {
        memoryTexts = append(memoryTexts, m.Content)
    }
    
    // 调用 LLM
    systemPrompt := fmt.Sprintf("你是%s的数字人，性格特点：%s", person.Name, person.Personality)
    reply, err := s.llm.ChatWithSystem(ctx, systemPrompt, content, memoryTexts)
    if err != nil {
        return "", err
    }
    
    return reply, nil
}
```

---

*文档版本：v1.0*  
*更新时间：2026-03-17*
