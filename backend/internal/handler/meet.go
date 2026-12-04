package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"meetplanner/internal/domain"
	"meetplanner/internal/service"
	"meetplanner/pkg/middleware"
	"meetplanner/pkg/respond"
)

type MeetHandler struct{ s *service.MeetService }

func NewMeetHandler(s *service.MeetService) *MeetHandler { return &MeetHandler{s} }

type createMeeting struct {
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Mode         string     `json:"mode"`
	DecisionMode string     `json:"decision_mode"`
	Deadline     *time.Time `json:"deadline"`
	Slots        []struct {
		StartsAt time.Time `json:"starts_at"`
		EndsAt   time.Time `json:"ends_at"`
		Priority int       `json:"priority"`
	} `json:"slots"`
}

func (h *MeetHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in createMeeting
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond.Error(w, 400, "invalid JSON")
		return
	}
	slots := make([]domain.Slot, 0, len(in.Slots))
	for _, x := range in.Slots {
		slots = append(slots, domain.Slot{StartsAt: x.StartsAt, EndsAt: x.EndsAt, Priority: x.Priority})
	}
	m, e := h.s.Create(r.Context(), middleware.UserID(r), domain.Meeting{Title: in.Title, Description: in.Description, Mode: in.Mode, DecisionMode: in.DecisionMode, Deadline: in.Deadline}, slots)
	if e != nil {
		respond.Error(w, 400, e.Error())
		return
	}
	respond.JSON(w, 201, m)
}
func (h *MeetHandler) List(w http.ResponseWriter, r *http.Request) {
	v, e := h.s.List(r.Context(), middleware.UserID(r))
	if e != nil {
		respond.Error(w, 500, "internal error")
		return
	}
	respond.JSON(w, 200, v)
}
func (h *MeetHandler) Get(w http.ResponseWriter, r *http.Request) {
	v, e := h.s.Get(r.Context(), r.PathValue("id"))
	if e != nil {
		status := 500
		if errors.Is(e, domain.ErrNotFound) {
			status = 404
		}
		respond.Error(w, status, e.Error())
		return
	}
	respond.JSON(w, 200, v)
}
func (h *MeetHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title       string     `json:"title"`
		Description string     `json:"description"`
		Deadline    *time.Time `json:"deadline"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond.Error(w, 400, "invalid JSON")
		return
	}
	v, e := h.s.Update(r.Context(), r.PathValue("id"), middleware.UserID(r), in.Title, in.Description, in.Deadline)
	if e != nil {
		respond.Error(w, 403, "forbidden")
		return
	}
	respond.JSON(w, 200, v)
}
func (h *MeetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if e := h.s.Delete(r.Context(), r.PathValue("id"), middleware.UserID(r)); e != nil {
		respond.Error(w, 403, "forbidden")
		return
	}
	w.WriteHeader(204)
}
func (h *MeetHandler) Vote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SlotID       string `json:"slot_id"`
		Availability string `json:"availability"`
		Comment      string `json:"comment"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond.Error(w, 400, "invalid JSON")
		return
	}
	e := h.s.Vote(r.Context(), r.PathValue("id"), in.SlotID, middleware.UserID(r), in.Availability, in.Comment)
	if e != nil {
		respond.Error(w, 400, e.Error())
		return
	}
	respond.JSON(w, 200, map[string]string{"status": "saved"})
}
func (h *MeetHandler) Finalize(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SlotID string `json:"slot_id"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond.Error(w, 400, "invalid JSON")
		return
	}
	if e := h.s.Finalize(r.Context(), r.PathValue("id"), middleware.UserID(r), in.SlotID); e != nil {
		respond.Error(w, 403, "forbidden")
		return
	}
	respond.JSON(w, 200, map[string]string{"status": "finalized"})
}

var _ = errors.Is
