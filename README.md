# 数字人墓碑 · EverMind

基于需求文档《数字人墓碑·永存》的 MVP 后端实现，提供用户与权限、逝者档案、死亡证明、数字人创建、文字对话、每日免费额度与支付占位等能力。

## 功能概览

- **用户与权限**：注册/登录（OpenID）、角色（逝者/家属/亲友）、JWT 认证
- **逝者档案**：家属创建逝者档案；身后创建需提交死亡证明、亲属关系证明、继承人知情同意书
- **数字人**：基于逝者创建数字人，配置访问模式（公开/仅邀请）、记忆事件
- **对话**：与数字人文字聊天，每日免费 3 次，超出需购买对话包；回复结合记忆图谱与系统人设
- **数据导入**：提交导入任务（文本/语音/照片/视频/问答），状态为 pending/processing/done
- **支付占位**：创建费 1999 元、年费 199 元、对话包 19.9 元/100 次；模拟支付接口供联调

## 快速开始

```bash
# 构建
go build -o evermind ./cmd/server

# 运行（默认 :8080）
./evermind
# 或
ADDR=:3000 JWT_SECRET=your-secret ./evermind
```

## API 说明

Base URL: `http://localhost:8080/api`

### 认证

- `POST /auth/register` — 注册（body: open_id, nickname, role 等）
- `POST /auth/login` — 登录（body: open_id）
- `GET /auth/me` — 当前用户（Header: `Authorization: Bearer <token>`）

### 逝者

- `POST /deceased` — 创建逝者档案
- `GET /deceased/{id}` — 获取逝者档案
- `POST /deceased/proof` — 提交死亡证明（death_cert_url 等）
- `GET /deceased/{id}/proof` — 获取证明状态

### 数字人

- `POST /persons` — 创建数字人（deceased_id, name, memory_events 等）
- `GET /persons/{id}` — 获取数字人（公开模式可不带 token）
- `PUT /persons/{id}/access` — 修改访问模式（public/invite）

### 对话

- `POST /chat/send` — 发送消息（body: person_id, content）
- `GET /chat/persons/{id}/quota` — 当日对话额度
- `GET /chat/persons/{id}/history` — 对话历史（?limit=50）

### 数据导入

- `POST /import` — 创建导入任务（deceased_id, data_type, file_url）

### 订单与支付

- `POST /orders` — 创建订单（person_id, product_type: create_fee | year_fee | chat_pack）
- `POST /orders/{orderId}/simulate-pay` — 模拟支付成功（仅开发）

## 数据与扩展

- 当前使用 **内存仓储**（`internal/repository/memory`），重启后数据清空；可替换为 `internal/repository/sqlite` 或 MySQL 实现相同接口。
- 对话回复使用 **Mock LLM**（`internal/llm/mock.go`）；接入真实大模型时实现 `service.LLMProvider` 并注入 `ChatService`。
- 环境变量：`ADDR`（监听地址）、`JWT_SECRET`（JWT 密钥）。

## 文档与规范

- 产品需求见根目录 `数字人墓碑·永存 .md`。
- 对话安全：上线前应在对话前展示「当前对话由 AI 生成，基于逝者生前数据，请理性看待」等提示（可由前端或网关统一展示）。
