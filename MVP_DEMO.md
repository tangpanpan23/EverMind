# EverMind MVP 演示文档

## 📋 项目概述

**EverMind（数字人墓碑）** - 基于 AI 大模型驱动的数字人格体托管平台

**Slogan**: 让爱永存，让记忆延续

---

## 🎯 MVP 功能清单

### ✅ 已实现功能

| 模块 | 功能 | 状态 | API |
|------|------|------|-----|
| **用户认证** | 注册/登录 | ✅ | POST /api/auth/register, /api/auth/login |
| **逝者档案** | 创建/查询 | ✅ | POST /api/deceased, GET /api/deceased/{id} |
| **死亡证明** | 提交/审核 | ✅ | POST /api/deceased/proof, GET /api/deceased/{id}/proof |
| **数字人** | 创建/查询/更新 | ✅ | POST /api/persons, GET /api/persons/{id}, PUT /api/persons/{id}/access |
| **对话系统** | 文字聊天/额度/历史 | ✅ | POST /api/chat/send, GET /api/chat/persons/{id}/quota, GET /api/chat/persons/{id}/history |
| **数据导入** | 创建任务 | ✅ | POST /api/import |
| **支付订单** | 创建/模拟支付 | ✅ | POST /api/orders, POST /api/orders/{id}/simulate-pay |
| **数据库** | SQLite 持久化 | ✅ | - |
| **LLM** | Mock/通义千问 | ✅ | - |

---

## 🚀 快速开始

### 1. 环境准备

```bash
# Go 1.22+
go version

# 进入项目目录
cd /Users/tal/Code/EverMind

# 安装依赖
go mod download
```

### 2. 启动服务

```bash
# 方式 1：直接运行
go run ./cmd/server

# 方式 2：构建后运行
go build -o evermind ./cmd/server
./evermind

# 方式 3：自定义配置
DB_PATH=./data/evermind.db JWT_SECRET=your-secret ADDR=:3000 ./evermind
```

### 3. 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `ADDR` | 监听地址 | `:8080` |
| `JWT_SECRET` | JWT 密钥 | `dev-secret-change-in-production` |
| `DB_PATH` | 数据库路径 | `./evermind.db` |
| `LLM_API_KEY` | LLM API 密钥（可选） | - |

---

## 📖 API 演示

### 1. 用户注册

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "open_id": "user123",
    "nickname": "张三",
    "phone": "13800138000",
    "role": "family"
  }'
```

**响应**:
```json
{
  "code": 201,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "xxx",
      "nickname": "张三",
      "role": "family"
    }
  }
}
```

### 2. 用户登录

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "open_id": "user123"
  }'
```

### 3. 创建逝者档案

```bash
curl -X POST http://localhost:8080/api/deceased \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "name": "李明",
    "gender": "male",
    "birth_date": "1950-01-01",
    "death_date": "2024-01-01",
    "bio": "一位慈祥的父亲"
  }'
```

### 4. 提交死亡证明

```bash
curl -X POST http://localhost:8080/api/deceased/proof \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "deceased_id": "xxx",
    "death_cert_url": "https://example.com/cert.pdf",
    "relation_proof_url": "https://example.com/relation.pdf",
    "consent_letter_url": "https://example.com/consent.pdf"
  }'
```

### 5. 创建数字人

```bash
curl -X POST http://localhost:8080/api/persons \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "deceased_id": "xxx",
    "name": "李明的数字人",
    "description": "温暖的父亲形象",
    "access_mode": "invite",
    "personality": "温和、慈祥，喜欢讲过去的故事",
    "memory_events": ["1950 年出生", "1980 年结婚", "1985 年生女"]
  }'
```

### 6. 与数字人对话

```bash
curl -X POST http://localhost:8080/api/chat/send \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "person_id": "xxx",
    "content": "爸爸，我想你了"
  }'
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "message_id": "xxx",
    "content": "孩子，爸爸也想你。记得你小时候...",
    "created_at": "2026-03-17T21:30:00Z"
  }
}
```

### 7. 查询对话额度

```bash
curl http://localhost:8080/api/chat/persons/xxx/quota \
  -H "Authorization: Bearer <token>"
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "date": "2026-03-17",
    "used_count": 1,
    "total_count": 3,
    "remaining": 2
  }
}
```

### 8. 创建订单（购买对话包）

```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "person_id": "xxx",
    "product_type": "chat_pack",
    "amount": 1999
  }'
```

### 9. 模拟支付

```bash
curl -X POST http://localhost:8080/api/orders/xxx/simulate-pay \
  -H "Authorization: Bearer <token>"
```

---

## 🗄️ 数据库结构

### 核心表

```sql
-- 用户表
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    open_id TEXT UNIQUE,
    nickname TEXT,
    role TEXT,
    created_at DATETIME
);

-- 逝者表
CREATE TABLE deceased (
    id TEXT PRIMARY KEY,
    creator_id TEXT,
    name TEXT,
    status TEXT,
    created_at DATETIME
);

-- 数字人表
CREATE TABLE digital_persons (
    id TEXT PRIMARY KEY,
    deceased_id TEXT,
    name TEXT,
    access_mode TEXT,
    created_at DATETIME
);

-- 对话表
CREATE TABLE conversations (
    id TEXT PRIMARY KEY,
    person_id TEXT,
    user_id TEXT,
    content TEXT,
    created_at DATETIME
);

-- 每日额度表
CREATE TABLE daily_quotas (
    id TEXT PRIMARY KEY,
    person_id TEXT,
    user_id TEXT,
    date DATE,
    used_count INTEGER,
    total_count INTEGER
);
```

---

## 💰 商业模式

### 收费项目

| 产品 | 价格 | 说明 |
|------|------|------|
| **创建费** | ¥1999 | 一次性，包含基础数字人生成 |
| **年费** | ¥199/年 | 托管费，每年赠送 100 次对话 |
| **对话包** | ¥19.9/100 次 | 额外对话次数 |
| **语音包** | ¥9.9/10 分钟 | 语音通话时长 |
| **社交托管** | ¥99/年 | 微信/QQ 账号代理 |

### 免费额度

- 每日免费 **3 次** 对话
- 基础数字人展示

---

## 🔒 安全机制

### 1. 权限控制

| 角色 | 权限 |
|------|------|
| **家属** | 创建/编辑数字人、管理访问权限、查看对话记录 |
| **亲友** | 与数字人对话（需授权） |
| **游客** | 仅浏览公共纪念页 |

### 2. 内容安全

- 敏感词过滤
- 伦理红线检查
- 情感提示（"当前对话由 AI 生成"）

### 3. 数据隐私

- JWT 认证
- 数据加密存储
- 访问审计日志

---

## 📊 系统架构

```
[用户端] 微信小程序/App
    ↓ HTTPS
[API 网关] 负载均衡、认证
    ↓
[EverMind 服务] Go + Chi
    ├── 用户服务
    ├── 逝者服务
    ├── 数字人服务
    ├── 对话服务
    └── 支付服务
    ↓
[存储层]
    ├── SQLite (业务数据)
    └── OSS (媒体文件)
[AI 引擎]
    ├── LLM (通义千问)
    └── 安全过滤
```

---

## 🎬 使用场景演示

### 场景 A：生前规划

```
1. 用户注册账号
2. 上传个人数据（照片、语音、文字）
3. 回答系统问答（约 200 题）
4. 指定数字遗产继承人
5. 签署电子授权书
```

### 场景 B：身后创建

```
1. 家属注册账号
2. 创建逝者档案
3. 提交死亡证明、亲属关系证明
4. 上传逝者数据（聊天记录、照片等）
5. 创建数字人
6. 设置访问权限
```

### 场景 C：日常缅怀

```
1. 亲友打开小程序
2. 选择要缅怀的逝者
3. 与数字人文字/语音聊天
4. 每日免费 3 次，超出需购买
```

### 场景 D：节日纪念

```
1. 清明节/忌日临近
2. 系统发送通知给家属
3. 数字人主动发送问候
4. 家属可分享纪念页面
```

---

## 📈 开发路线图

### MVP（当前）
- ✅ 文字对话
- ✅ 每日免费额度
- ✅ 基础支付
- ✅ SQLite 持久化

### V1.0（1-3 个月）
- [ ] 语音消息交互
- [ ] 真实 LLM 集成
- [ ] 数字资产托管
- [ ] 家属后台

### V2.0（3-6 个月）
- [ ] 视频通话
- [ ] 社交账号托管
- [ ] 区块链遗嘱
- [ ] VR 纪念空间

---

## 🛠️ 技术栈

| 层级 | 技术 |
|------|------|
| **后端** | Go 1.22 + Chi Router |
| **数据库** | SQLite (可切换 MySQL) |
| **认证** | JWT |
| **LLM** | 通义千问 (可扩展) |
| **部署** | Docker + K8s |

---

## 📝 下一步计划

1. **接入真实 LLM** - 通义千问 API
2. **实现语音功能** - ASR/TTS集成
3. **开发小程序前端** - 微信小程序
4. **支付对接** - 微信支付
5. **压力测试** - 性能优化

---

*文档版本：v1.0*  
*更新时间：2026-03-17*  
*项目地址：/Users/tal/Code/EverMind*
