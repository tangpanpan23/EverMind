package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/evermind/digital-tombstone/internal/service"
)

type DeceasedHandler struct {
	svc *service.DeceasedService
}

func NewDeceasedHandler(svc *service.DeceasedService) *DeceasedHandler {
	return &DeceasedHandler{svc: svc}
}

type CreateDeceasedReq struct {
	RealName  string  `json:"real_name"`
	BirthDate *string `json:"birth_date"` // ISO date
	DeathDate *string `json:"death_date"`
	Biography string  `json:"biography"`
}

func (h *DeceasedHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	var req CreateDeceasedReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.RealName == "" {
		Error(w, http.StatusBadRequest, "real_name required")
		return
	}
	in := service.CreateDeceasedInput{
		RealName:  req.RealName,
		BirthDate: parseDate(req.BirthDate),
		DeathDate: parseDate(req.DeathDate),
		Biography: req.Biography,
	}
	d, err := h.svc.Create(r.Context(), userID, in)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	Created(w, d)
}

func (h *DeceasedHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	deceasedID := chi.URLParam(r, "id")
	if deceasedID == "" {
		Error(w, http.StatusBadRequest, "id required")
		return
	}
	d, err := h.svc.Get(r.Context(), userID, deceasedID)
	if err != nil {
		if err == service.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, d)
}

type SubmitProofReq struct {
	DeceasedID       string `json:"deceased_id"`
	DeathCertURL     string `json:"death_cert_url"`
	RelationProofURL string `json:"relation_proof_url"`
	ConsentDocURL    string `json:"consent_doc_url"`
}

func (h *DeceasedHandler) SubmitProof(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	var req SubmitProofReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.DeceasedID == "" || req.DeathCertURL == "" {
		Error(w, http.StatusBadRequest, "deceased_id and death_cert_url required")
		return
	}
	in := service.SubmitProofInput{
		DeceasedID:       req.DeceasedID,
		DeathCertURL:     req.DeathCertURL,
		RelationProofURL: req.RelationProofURL,
		ConsentDocURL:    req.ConsentDocURL,
	}
	p, err := h.svc.SubmitProof(r.Context(), userID, in)
	if err != nil {
		if err == service.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, p)
}

func (h *DeceasedHandler) GetProof(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	deceasedID := chi.URLParam(r, "id")
	if deceasedID == "" {
		Error(w, http.StatusBadRequest, "id required")
		return
	}
	p, err := h.svc.GetProof(r.Context(), userID, deceasedID)
	if err != nil {
		if err == service.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		Error(w, http.StatusNotFound, "not found")
		return
	}
	OK(w, p)
}
