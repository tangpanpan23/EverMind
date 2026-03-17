# EverMind - MVP 实现计划

## 📋 项目概述

**EverMind（数字人墓碑）** - 基于 AI 大模型驱动的数字人格体托管平台

**MVP 目标**：实现核心功能，支持微信小程序，积累第一批付费用户

---

## ✅ 已完成功能

### 1. 项目架构
- ✅ Go 语言后端框架
- ✅ Chi 路由中间件
- ✅ JWT 认证系统
- ✅ 内存仓储（可替换 SQLite/MySQL）
- ✅ Mock LLM 提供商

### 2. 用户与权限
- ✅ 用户注册/登录（OpenID）
- ✅ 角色系统（逝者/家属/亲友/游客）
- ✅ JWT Token 认证
- ✅ 权限管理服务

### 3. 逝者档案
- ✅ 创建逝者档案
- ✅ 提交死亡证明
- ✅ 审核证明状态

### 4. 数字人
- ✅ 创建数字人
- ✅ 配置访问模式（公开/邀请）
- ✅ 记忆事件存储

### 5. 对话系统
- ✅ 文字聊天接口
- ✅ 每日免费额度（3 次）
- ✅ 对话历史记录
- ✅ Mock LLM 回复

### 6. 数据导入
- ✅ 创建导入任务
- ✅ 支持多种数据类型

### 7. 支付（占位）
- ✅ 创建订单
- ✅ 模拟支付接口
- ✅ 订阅管理

---

## 🚀 MVP 待实现功能

### 优先级 P0（核心功能）

#### 1. 数据库持久化
**当前状态**：内存仓储（重启数据清空）
**需要实现**：
- [ ] SQLite 仓储实现（`internal/repository/sqlite/`）
- [ ] 数据表初始化脚本
- [ ] 替换 main.go 中的仓储实例

**实现文件**：
```
internal/repository/sqlite/
├── sqlite.go          # 数据库连接
├── user_repo.go       # 用户仓储
├── deceased_repo.go   # 逝者仓储
├── person_repo.go     # 数字人仓储
├── conversation_repo.go  # 对话仓储
└── migration.go       # 数据库迁移
```

#### 2. 真实 LLM 集成
**当前状态**：Mock Provider（固定回复）
**需要实现**：
- [ ] 接入真实大模型（Qwen/GLM/Llama）
- [ ] Prompt 模板管理
- [ ] 记忆检索增强
- [ ] 回复安全过滤

**实现文件**：
```
internal/llm/
├── provider.go        # LLM 接口定义
├── qwen.go            # 通义千问实现
├── prompt.go          # Prompt 模板
└── safety.go          # 安全过滤
```

#### 3. 对话额度管理
**当前状态**：基础额度检查
**需要实现**：
- [ ] 每日免费 3 次逻辑
- [ ] 对话包购买后增加额度
- [ ] 额度重置定时任务

**实现文件**：
```
internal/service/
└── quota_service.go   # 额度管理服务
```

---

### 优先级 P1（重要功能）

#### 4. 死亡证明审核流程
**需要实现**：
- [ ] 家属身份验证
- [ ] 证明文件上传（OSS）
- [ ] 审核状态流转
- [ ] 审核通知

#### 5. 数字人记忆系统
**需要实现**：
- [ ] 记忆图谱构建
- [ ] 记忆检索算法
- [ ] 对话中记忆调用

#### 6. 支付集成
**需要实现**：
- [ ] 微信支付对接
- [ ] 订单状态管理
- [ ] 支付回调处理
- [ ] 发票开具

---

### 优先级 P2（增强功能）

#### 7. 语音消息
**需要实现**：
- [ ] 语音上传（OSS）
- [ ] 语音转文本（ASR）
- [ ] 文本转语音（TTS）
- [ ] 声音克隆集成

#### 8. 社交账号托管
**需要实现**：
- [ ] 微信 API 对接
- [ ] 自动回复规则
- [ ] 消息审核流程

#### 9. 数字资产继承
**需要实现**：
- [ ] 资产上传存储
- [ ] 智能合约遗嘱
- [ ] 继承触发逻辑

---

## 📁 目录结构

```
/Users/tal/Code/EverMind/
├── cmd/
│   └── server/
│       └── main.go              # 服务入口
├── internal/
│   ├── domain/                  # 领域模型
│   │   ├── user.go             # ✅ 已完成
│   │   ├── deceased.go         # ✅ 已完成
│   │   ├── digital_person.go   # ✅ 已完成
│   │   ├── chat.go             # ✅ 已完成
│   │   ├── payment.go          # ✅ 已完成
│   │   └── data_import.go      # ✅ 已完成
│   ├── handler/                 # HTTP 处理器
│   │   ├── auth_handler.go     # ✅ 已完成
│   │   ├── deceased_handler.go # ✅ 已完成
│   │   ├── person_handler.go   # ✅ 已完成
│   │   ├── chat_handler.go     # ✅ 已完成
│   │   ├── payment_handler.go  # ✅ 已完成
│   │   └── import_handler.go   # ✅ 已完成
│   ├── service/                 # 业务逻辑
│   │   ├── auth_service.go     # ✅ 已完成
│   │   ├── deceased_service.go # ✅ 已完成
│   │   ├── person_service.go   # ✅ 已完成
│   │   ├── chat_service.go     # ✅ 已完成
│   │   └── permission.go       # ✅ 已完成
│   ├── repository/              # 数据仓储
│   │   ├── memory/             # ✅ 内存仓储（已完成）
│   │   └── sqlite/             # 🔄 SQLite 仓储（待实现）
│   └── llm/                     # 大模型集成
│       ├── mock.go             # ✅ Mock Provider
│       └── qwen.go             # 🔄 真实 LLM（待实现）
├── pkg/
│   └── auth/
│       └── jwt.go              # ✅ JWT 管理
├── README.md                    # ✅ 项目说明
├── 数字人墓碑·永存 .md          # ✅ 需求文档
├── go.mod                       # ✅ Go 模块定义
└── MVP_IMPLEMENTATION.md        # 📝 本文件
```

---

## 🎯 MVP 实现步骤

### 第一阶段：数据库持久化（1-2 天）

**目标**：替换内存仓储为 SQLite，数据持久化

1. **创建数据库 Schema**
```sql
-- users 表
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    open_id TEXT UNIQUE,
    phone TEXT,
    nickname TEXT,
    avatar_url TEXT,
    role TEXT,
    created_at DATETIME,
    updated_at DATETIME
);

-- deceased 表
CREATE TABLE deceased (
    id TEXT PRIMARY KEY,
    creator_id TEXT,
    name TEXT,
    birth_date DATE,
    death_date DATE,
    bio TEXT,
    created_at DATETIME
);

-- digital_persons 表
CREATE TABLE digital_persons (
    id TEXT PRIMARY KEY,
    deceased_id TEXT,
    name TEXT,
    access_mode TEXT,
    memory_events TEXT,
    created_at DATETIME
);

-- conversations 表
CREATE TABLE conversations (
    id TEXT PRIMARY KEY,
    person_id TEXT,
    user_id TEXT,
    content TEXT,
    role TEXT,
    created_at DATETIME
);

-- daily_quotas 表
CREATE TABLE daily_quotas (
    id TEXT PRIMARY KEY,
    person_id TEXT,
    user_id TEXT,
    date DATE,
    used_count INTEGER,
    total_count INTEGER
);
```

2. **实现 SQLite 仓储**
- 实现 `UserRepo`、`DeceasedRepo`、`DigitalPersonRepo` 等
- 实现相同接口，便于替换

3. **更新 main.go**
- 替换 `memory.NewStore()` 为 `sqlite.NewDB()`

---

### 第二阶段：LLM 集成（2-3 天）

**目标**：接入真实大模型，提升对话质量

1. **选择 LLM 提供商**
- 阿里云通义千问（Qwen）
- 智谱 AI（GLM）
- 本地部署（Llama-3-8B）

2. **实现 LLM Provider**
```go
type LLMProvider interface {
    Chat(ctx context.Context, prompt string, memory []string) (string, error)
}

// QwenProvider 实现
type QwenProvider struct {
    apiKey string
    model  string
}
```

3. **Prompt 工程**
```go
// 对话 Prompt 模板
const chatPrompt = `
你是一个数字人助手，基于逝者生前的数据生成回复。

逝者人设：{personality}
记忆片段：{memories}
对话历史：{history}

用户：{user_input}
数字人：
`
```

4. **安全过滤**
- 敏感词过滤
- 伦理红线检查
- 情感提示

---

### 第三阶段：额度管理（1 天）

**目标**：实现每日免费 3 次，付费购买额度

1. **额度检查逻辑**
```go
func (s *ChatService) CheckQuota(ctx context.Context, personID, userID string) error {
    quota, err := s.quotaRepo.GetDailyQuota(ctx, personID, userID, today)
    if err != nil {
        return err
    }
    if quota.UsedCount >= quota.TotalCount {
        return ErrQuotaExhausted
    }
    return nil
}
```

2. **购买对话包**
- 创建订单 → 支付成功 → 增加额度

3. **定时重置**
- 每天 0 点重置免费额度

---

### 第四阶段：测试与优化（2-3 天）

**目标**：确保 MVP 稳定运行

1. **单元测试**
- 服务层测试
- 仓储层测试

2. **集成测试**
- API 接口测试
- 完整流程测试

3. **性能优化**
- 数据库索引
- 连接池优化
- 缓存策略

---

## 📊 MVP 验收标准

### 功能验收
- [ ] 用户可以注册/登录
- [ ] 家属可以创建逝者档案
- [ ] 可以创建数字人
- [ ] 可以与数字人文字聊天
- [ ] 每日免费 3 次对话
- [ ] 可以购买对话包
- [ ] 数据持久化（重启不丢失）

### 性能验收
- [ ] API 响应时间 < 500ms
- [ ] 支持 100 并发用户
- [ ] 对话生成时间 < 3s

### 安全验收
- [ ] JWT 认证正常
- [ ] 权限控制正常
- [ ] 敏感词过滤正常

---

## 🛠️ 开发工具

### 必装工具
```bash
# Go 1.21+
go version

# SQLite
brew install sqlite

# API 测试
brew install httpie  # 或 postman
```

### 开发命令
```bash
# 运行服务
go run ./cmd/server

# 运行测试
go test ./...

# 构建
go build -o evermind ./cmd/server

# 格式化
go fmt ./...

# 代码检查
go vet ./...
```

---

## 📝 下一步行动

**立即开始**：
1. 阅读需求文档（`数字人墓碑·永存 .md`）
2. 查看现有代码结构
3. 选择优先级 P0 的功能开始实现

**推荐顺序**：
1. **SQLite 持久化** - 最基础，其他功能依赖
2. **LLM 集成** - 提升对话质量
3. **额度管理** - 商业化基础

**需要帮助时**：
- 查看 `README.md` 了解 API 说明
- 查看 `数字人墓碑·永存 .md` 了解详细需求
- 查看现有代码了解实现风格

---

*MVP 预计开发周期：7-10 天*  
*文档更新时间：2026-03-17*
