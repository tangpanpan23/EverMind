package domain

import "time"

// Role 用户角色：逝者(生前)、家属、亲友、游客
type Role string

const (
	RoleDeceased  Role = "deceased"  // 逝者（生前创建自己的数字人）
	RoleFamily    Role = "family"    // 家属（继承人）
	RoleVisitor   Role = "visitor"   // 亲友（访客）
	RoleTourist   Role = "tourist"   // 游客（仅浏览纪念页）
)

// User 用户
type User struct {
	ID        string    `json:"id"`
	OpenID    string    `json:"-"` // 微信 OpenID，可选
	Phone     string    `json:"phone,omitempty"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FamilyRelation 家属与逝者的关系
type FamilyRelation struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`       // 家属用户ID
	DeceasedID  string    `json:"deceased_id"`   // 逝者ID
	Relation    string    `json:"relation"`     // 关系：配偶、子女、父母等
	IsPrimary   bool      `json:"is_primary"`   // 是否主继承人
	VerifiedAt  *time.Time `json:"verified_at"` // 证明审核通过时间
	CreatedAt   time.Time `json:"created_at"`
}
