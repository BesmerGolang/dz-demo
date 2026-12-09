package handlers

import (
	"dz7/AuthService/external"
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
	Phone string
}
type VerifyRequest struct {
	Phone string
	Code  string
}
type LoginRequest struct {
	Phone string
	Code  string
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
	err = h.CodeClient.Generate(req.Phone)
	if err != nil {
		res.Json(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Json(w, "Code was sended", http.StatusOK)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, err := req.HandleBody[LoginRequest](w, r)
	if err != nil {
		return
	}
	err = h.CodeClient.Verify(req.Phone, req.Code)
	if err != nil {
		res.Json(w, err.Error(), http.StatusUnauthorized)
		return
	}
	token, err := h.JWT.Create(req.Phone)
	if err != nil {
		res.Json(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Json(w, map[string]string{"token": token}, http.StatusOK)
}
