package handlers

import (
	"dz7/AuthService/external"
	"dz7/AuthService/middleware"
	"dz7/pkg/jwt"
	"dz7/pkg/req"
	"dz7/pkg/res"
	"net/http"
)

type AuthHandler struct {
	CodeClient *external.CodeClient
	JWT        *jwt.JWT
}
type RegisterRequest struct {
	Phone string `json:"phone" validate:"required"`
}
type LoginRequest struct {
	SessionID string `json:"sessionId" validate:"required"`
	Code      int    `json:"code" validate:"required"`
}

func NewAuthHandler(codeClient *external.CodeClient, jwt *jwt.JWT) *AuthHandler {
	return &AuthHandler{
		CodeClient: codeClient,
		JWT:        jwt,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	req, err := req.HandleBody[RegisterRequest](w, r)
	if err != nil {
		return
	}
	sessionID, err := h.CodeClient.Generate(req.Phone)
	if err != nil {
		res.Json(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Json(w, map[string]string{"sessionId": sessionID}, http.StatusOK)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, err := req.HandleBody[LoginRequest](w, r)
	if err != nil {
		return
	}
	phone, err := h.CodeClient.Verify(req.SessionID, req.Code)
	if err != nil {
		res.Json(w, err.Error(), http.StatusUnauthorized)
		return
	}
	token, err := h.JWT.Create(phone)
	if err != nil {
		res.Json(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Json(w, map[string]string{"token": token}, http.StatusOK)
}
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	phone, ok := r.Context().Value(middleware.PhoneKey).(string)
	if !ok {
		res.Json(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	res.Json(w, map[string]string{"phone": phone}, http.StatusOK)
}
