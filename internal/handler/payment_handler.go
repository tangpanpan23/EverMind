package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/repository"
	"github.com/google/uuid"
)

// PaymentHandler 支付相关：创建订单、模拟支付回调（MVP 占位）
type PaymentHandler struct {
	orderRepo repository.OrderRepo
	subRepo   repository.SubscriptionRepo
}

func NewPaymentHandler(orderRepo repository.OrderRepo, subRepo repository.SubscriptionRepo) *PaymentHandler {
	return &PaymentHandler{orderRepo: orderRepo, subRepo: subRepo}
}

type CreateOrderReq struct {
	PersonID    string        `json:"person_id"`
	ProductType domain.ProductType `json:"product_type"`
}

// 价格（分）
var productPriceCents = map[domain.ProductType]int64{
	domain.ProductCreateFee: 199900, // 1999元
	domain.ProductYearFee:   19900,  // 199元
	domain.ProductChatPack:  1990,   // 19.9元/100次
}

func (h *PaymentHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	var req CreateOrderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	amount, ok := productPriceCents[req.ProductType]
	if !ok {
		Error(w, http.StatusBadRequest, "unsupported product_type")
		return
	}
	o := &domain.Order{
		ID:          uuid.New().String(),
		UserID:      userID,
		PersonID:    req.PersonID,
		ProductType: req.ProductType,
		AmountCents: amount,
		Status:      domain.OrderPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := h.orderRepo.Create(r.Context(), o); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, map[string]interface{}{
		"order_id": o.ID,
		"amount_cents": o.AmountCents,
		"status": o.Status,
	})
}

// SimulatePay 模拟支付成功（仅开发用）
func (h *PaymentHandler) SimulatePay(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	orderID := chi.URLParam(r, "orderId")
	if orderID == "" {
		Error(w, http.StatusBadRequest, "orderId required")
		return
	}
	o, err := h.orderRepo.GetByID(r.Context(), orderID)
	if err != nil || o == nil {
		Error(w, http.StatusNotFound, "order not found")
		return
	}
	if o.UserID != userID {
		Error(w, http.StatusForbidden, "forbidden")
		return
	}
	now := time.Now()
	o.Status = domain.OrderPaid
	o.PaidAt = &now
	o.UpdatedAt = now
	if err := h.orderRepo.Update(r.Context(), o); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if o.ProductType == domain.ProductYearFee && o.PersonID != "" {
		sub, _ := h.subRepo.GetByPersonID(r.Context(), o.PersonID)
		expires := now.AddDate(1, 0, 0)
		if sub != nil {
			if sub.ExpiresAt.After(now) {
				expires = sub.ExpiresAt.AddDate(1, 0, 0)
			}
			sub.ExpiresAt = expires
			sub.UpdatedAt = now
			_ = h.subRepo.Update(r.Context(), sub)
		} else {
			_ = h.subRepo.Create(r.Context(), &domain.Subscription{
				ID:        uuid.New().String(),
				PersonID:  o.PersonID,
				UserID:    userID,
				ExpiresAt: expires,
				CreatedAt: now,
				UpdatedAt: now,
			})
		}
	}
	OK(w, map[string]string{"status": "paid"})
}
