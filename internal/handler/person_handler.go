package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/evermind/digital-tombstone/internal/domain"
	"github.com/evermind/digital-tombstone/internal/service"
)

type PersonHandler struct {
	svc *service.PersonService
}

func NewPersonHandler(svc *service.PersonService) *PersonHandler {
	return &PersonHandler{svc: svc}
}

type MemoryEventReq struct {
	Event       string  `json:"event"`
	Description string  `json:"description"`
	OccurredAt  *string `json:"occurred_at"`
}

type CreatePersonReq struct {
	DeceasedID   string          `json:"deceased_id"`
	Name         string          `json:"name"`
	AvatarURL    string          `json:"avatar_url"`
	VoiceModelID string          `json:"voice_model_id"`
	LoraModelID  string          `json:"lora_model_id"`
	AccessMode   domain.AccessMode `json:"access_mode"`
	MemoryEvents []MemoryEventReq `json:"memory_events"`
}

func (h *PersonHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	if userID == "" {
		Error(w, http.StatusUnauthorized, "login required")
		return
	}
	var req CreatePersonReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.DeceasedID == "" || req.Name == "" {
		Error(w, http.StatusBadRequest, "deceased_id and name required")
		return
	}
	var events []service.MemoryEventInput
	for _, e := range req.MemoryEvents {
		events = append(events, service.MemoryEventInput{
			Event:       e.Event,
			Description: e.Description,
			OccurredAt:  parseDate(e.OccurredAt),
		})
	}
	in := service.CreatePersonInput{
		DeceasedID:   req.DeceasedID,
		Name:         req.Name,
		AvatarURL:    req.AvatarURL,
		VoiceModelID: req.VoiceModelID,
		LoraModelID:  req.LoraModelID,
		AccessMode:   req.AccessMode,
		MemoryEvents: events,
	}
	if in.AccessMode == "" {
		in.AccessMode = domain.AccessInvite
	}
	p, err := h.svc.Create(r.Context(), userID, in)
	if err != nil {
		if err == service.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	Created(w, p)
}

func (h *PersonHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := UserID(r.Context())
	personID := chi.URLParam(r, "id")
	if personID == "" {
		Error(w, http.StatusBadRequest, "id required")
		return
	}
	var p *domain.DigitalPerson
	var err error
	if userID != "" {
		p, err = h.svc.Get(r.Context(), userID, personID)
	} else {
		p, err = h.svc.GetPublic(r.Context(), personID)
	}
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

type UpdateAccessReq struct {
	AccessMode domain.AccessMode `json:"access_mode"`
}

func (h *PersonHandler) UpdateAccess(w http.ResponseWriter, r *http.Request) {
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
	var req UpdateAccessReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := h.svc.UpdateAccess(r.Context(), userID, personID, req.AccessMode); err != nil {
		if err == service.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	OK(w, map[string]string{"status": "ok"})
}
