package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/evermind/digital-tombstone/internal/service"
)

type ChatHandler struct {
	svc *service.ChatService
}

func NewChatHandler(svc *service.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

type SendMessageReq struct {
	PersonID string `json:"person_id"`
	Content  string `json:"content"`
}

func (h *ChatHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	var req SendMessageReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.PersonID == "" {
		Error(w, http.StatusBadRequest, "person_id required")
		return
	}
	msg, err := h.svc.SendMessage(r.Context(), userID, req.PersonID, req.Content)
	if err != nil {
		if err == service.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		if err == service.ErrQuotaExceeded {
			Error(w, http.StatusPaymentRequired, "daily chat quota exceeded")
			return
		}
		if err == service.ErrPersonDormant {
			Error(w, http.StatusBadRequest, "digital person is dormant")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, msg)
}

func (h *ChatHandler) GetQuota(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	personID := chi.URLParam(r, "id")
	if personID == "" {
		Error(w, http.StatusBadRequest, "id required")
		return
	}
	quota, err := h.svc.GetQuota(r.Context(), userID, personID)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, quota)
}

func (h *ChatHandler) ListHistory(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	personID := chi.URLParam(r, "id")
	if personID == "" {
		Error(w, http.StatusBadRequest, "id required")
		return
	}
	limit := 50
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
		}
	}
	list, err := h.svc.ListHistory(r.Context(), userID, personID, limit)
	if err != nil {
		if err == service.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, map[string]interface{}{"messages": list})
}
