package domain

import "time"

// Deceased 逝者档案（身后创建需证明）
type Deceased struct {
	ID              string     `json:"id"`
	RealName        string     `json:"real_name"`
	BirthDate       *time.Time `json:"birth_date,omitempty"`
	DeathDate       *time.Time `json:"death_date,omitempty"`
	Biography       string     `json:"biography,omitempty"`
	CreatedByUserID string     `json:"created_by_user_id"` // 创建人（家属）
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// ProofStatus 证明审核状态
type ProofStatus string

const (
	ProofPending  ProofStatus = "pending"  // 待审核
	ProofApproved ProofStatus = "approved" // 已通过
	ProofRejected ProofStatus = "rejected" // 已拒绝
)

// DeathProof 逝者死亡证明与授权（身后创建必备）
type DeathProof struct {
	ID                  string      `json:"id"`
	DeceasedID          string      `json:"deceased_id"`
	DeathCertURL        string      `json:"death_cert_url"`         // 死亡证明文件
	RelationProofURL    string      `json:"relation_proof_url"`     // 亲属关系证明
	ConsentDocURL       string      `json:"consent_doc_url"`        // 第一顺位继承人知情同意书
	Status              ProofStatus `json:"status"`
	RejectReason        string      `json:"reject_reason,omitempty"`
	ReviewedBy          string      `json:"reviewed_by,omitempty"`
	ReviewedAt          *time.Time  `json:"reviewed_at,omitempty"`
	SubmittedByUserID    string      `json:"submitted_by_user_id"`
	CreatedAt           time.Time   `json:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at"`
}
