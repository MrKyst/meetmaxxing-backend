package handler

import (
	"encoding/json"
	"meetplanner/internal/service"
	"meetplanner/pkg/middleware"
	"meetplanner/pkg/respond"
	"net/http"
)

type AuthHandler struct{ s *service.AuthService }

func NewAuthHandler(s *service.AuthService) *AuthHandler { return &AuthHandler{s} }

type credentials struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond.Error(w, 400, "invalid JSON")
		return
	}
	u, t, e := h.s.Register(r.Context(), in.Email, in.DisplayName, in.Password)
	if e != nil {
		respond.Error(w, 400, e.Error())
		return
	}
	respond.JSON(w, 201, map[string]any{"user": u, "token": t})
}
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond.Error(w, 400, "invalid JSON")
		return
	}
	u, t, e := h.s.Login(r.Context(), in.Email, in.Password)
	if e != nil {
		respond.Error(w, 401, "invalid credentials")
		return
	}
	respond.JSON(w, 200, map[string]any{"user": u, "token": t})
}
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u, e := h.s.User(r.Context(), middleware.UserID(r))
	if e != nil {
		respond.Error(w, 404, "user not found")
		return
	}
	respond.JSON(w, 200, u)
}
