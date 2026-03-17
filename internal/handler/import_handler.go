package handler

import (
	"encoding/json"
	"net/http"

	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/repository"
	"github.com/evermind/digital-tombstone/internal/service"
	"github.com/google/uuid"
	"time"
)

type ImportHandler struct {
	importRepo repository.ImportJobRepo
	perm       *service.Permission
}

func NewImportHandler(importRepo repository.ImportJobRepo, perm *service.Permission) *ImportHandler {
	return &ImportHandler{importRepo: importRepo, perm: perm}
}

type CreateImportReq struct {
	DeceasedID   string           `json:"deceased_id"`
	DataType     domain.DataType   `json:"data_type"`
	FileURL      string           `json:"file_url"`
	ExtraPayload string           `json:"extra_payload"`
}

func (h *ImportHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	var req CreateImportReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.DeceasedID == "" || req.DataType == "" {
		Error(w, http.StatusBadRequest, "deceased_id and data_type required")
		return
	}
	ok, err := h.perm.CanManageDeceased(r.Context(), userID, req.DeceasedID)
	if err != nil || !ok {
		Error(w, http.StatusForbidden, "forbidden")
		return
	}
	j := &domain.ImportJob{
		ID:           uuid.New().String(),
		DeceasedID:   req.DeceasedID,
		DataType:     req.DataType,
		FileURL:      req.FileURL,
		ExtraPayload: req.ExtraPayload,
		Status:       domain.ImportPending,
		CreatedBy:    userID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := h.importRepo.Create(r.Context(), j); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	Created(w, j)
}
