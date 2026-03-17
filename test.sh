#!/bin/bash

# EverMind MVP 测试脚本

echo "🚀 EverMind MVP 测试脚本"
echo "========================"
echo ""

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装，请先安装 Go 1.22+"
    echo "   下载地址：https://go.dev/dl/"
    exit 1
fi

echo "✅ Go 版本：$(go version)"
echo ""

# 下载依赖
echo "📦 下载依赖..."
go mod download
echo ""

# 构建
echo "🔨 构建项目..."
go build -o evermind ./cmd/server
if [ $? -ne 0 ]; then
    echo "❌ 构建失败"
    exit 1
fi
echo "✅ 构建成功"
echo ""

# 启动服务（后台）
echo "🚀 启动服务..."
export DB_PATH=./test_evermind.db
export JWT_SECRET=test-secret
export ADDR=:8080

./evermind &
SERVER_PID=$!
echo "✅ 服务已启动 (PID: $SERVER_PID)"
echo ""

# 等待服务启动
sleep 2

# 健康检查
echo "🏥 健康检查..."
curl -s http://localhost:8080/health
echo ""
echo ""

# 测试 API
echo "📝 测试 API..."

# 1. 注册
echo "1️⃣  用户注册..."
REGISTER_RESP=$(curl -s -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "open_id": "test_user",
    "nickname": "测试用户",
    "role": "family"
  }')
echo "$REGISTER_RESP" | jq .
TOKEN=$(echo "$REGISTER_RESP" | jq -r '.data.token')
echo ""

# 2. 创建逝者
echo "2️⃣  创建逝者档案..."
DECEASED_RESP=$(curl -s -X POST http://localhost:8080/api/deceased \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "李明",
    "gender": "male",
    "birth_date": "1950-01-01",
    "death_date": "2024-01-01",
    "bio": "一位慈祥的父亲"
  }')
echo "$DECEASED_RESP" | jq .
DECEASED_ID=$(echo "$DECEASED_RESP" | jq -r '.data.id')
echo ""

# 3. 创建数字人
echo "3️⃣  创建数字人..."
PERSON_RESP=$(curl -s -X POST http://localhost:8080/api/persons \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "deceased_id": "'$DECEASED_ID'",
    "name": "李明的数字人",
    "description": "温暖的父亲形象",
    "access_mode": "invite",
    "personality": "温和、慈祥"
  }')
echo "$PERSON_RESP" | jq .
PERSON_ID=$(echo "$PERSON_RESP" | jq -r '.data.id')
echo ""

# 4. 对话
echo "4️⃣  与数字人对话..."
CHAT_RESP=$(curl -s -X POST http://localhost:8080/api/chat/send \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "person_id": "'$PERSON_ID'",
    "content": "爸爸，我想你了"
  }')
echo "$CHAT_RESP" | jq .
echo ""

# 5. 查询额度
echo "5️⃣  查询对话额度..."
QUOTA_RESP=$(curl -s http://localhost:8080/api/chat/persons/$PERSON_ID/quota \
  -H "Authorization: Bearer $TOKEN")
echo "$QUOTA_RESP" | jq .
echo ""

# 停止服务
echo "🛑 停止服务..."
kill $SERVER_PID
rm -f test_evermind.db

echo ""
echo "✅ 测试完成！"
