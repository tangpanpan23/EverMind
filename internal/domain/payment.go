package domain

import "time"

// ProductType 收费项目
type ProductType string

const (
	ProductCreateFee  ProductType = "create_fee"   // 创建费 1999
	ProductYearFee    ProductType = "year_fee"     // 年费 199
	ProductChatPack   ProductType = "chat_pack"     // 对话包 19.9/100次
	ProductVideoPack  ProductType = "video_pack"   // 视频分钟包
	ProductSocial     ProductType = "social"      // 社交账号托管 99/年
)

// Order 订单
type Order struct {
	ID           string      `json:"id"`
	UserID       string      `json:"user_id"`
	PersonID     string      `json:"person_id,omitempty"`
	ProductType  ProductType `json:"product_type"`
	AmountCents  int64       `json:"amount_cents"`
	Status       OrderStatus `json:"status"`
	PaidAt       *time.Time  `json:"paid_at,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// OrderStatus 订单状态
type OrderStatus string

const (
	OrderPending   OrderStatus = "pending"
	OrderPaid      OrderStatus = "paid"
	OrderRefunded  OrderStatus = "refunded"
	OrderCancelled OrderStatus = "cancelled"
)

// Subscription 续费订阅（年费）
type Subscription struct {
	ID         string     `json:"id"`
	PersonID   string     `json:"person_id"`
	UserID     string     `json:"user_id"`
	ExpiresAt  time.Time  `json:"expires_at"`
	Notify30   bool       `json:"notify_30"`
	Notify7    bool       `json:"notify_7"`
	Notify1    bool       `json:"notify_1"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
