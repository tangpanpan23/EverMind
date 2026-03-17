package handler

import (
	"encoding/json"
	"net/http"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type RegisterReq struct {
	OpenID    string      `json:"open_id"`
	Phone     string      `json:"phone"`
	Nickname  string      `json:"nickname"`
	AvatarURL string      `json:"avatar_url"`
	Role      domain.Role `json:"role"`
}

type LoginReq struct {
	OpenID string `json:"open_id"`
}

type AuthResp struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Role == "" {
		req.Role = domain.RoleVisitor
	}
	user, token, err := h.auth.Register(r.Context(), service.RegisterInput{
		OpenID:    req.OpenID,
		Phone:     req.Phone,
		Nickname:  req.Nickname,
		AvatarURL: req.AvatarURL,
		Role:      req.Role,
	})
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	Created(w, AuthResp{Token: token, User: user})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	user, token, err := h.auth.LoginByOpenID(r.Context(), req.OpenID)
	if err != nil {
		if err == service.ErrNotFound {
			Error(w, http.StatusNotFound, "user not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, AuthResp{Token: token, User: user})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	user, err := h.auth.GetUser(r.Context(), userID)
	if err != nil || user == nil {
		Error(w, http.StatusNotFound, "user not found")
		return
	}
	OK(w, user)
}
