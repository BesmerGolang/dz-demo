package handlers

import (
	"dz7/GenerateService/service"
	config "dz7/configs"
	"dz7/pkg/req"
	"dz7/pkg/res"
	"fmt"
	"net/http"
)

type CodeHandlerDeps struct {
	*config.CodeConfig
	*service.CodeService
}
type CodeHandler struct {
	*config.CodeConfig
	*service.CodeService
}
type GenerateRequest struct {
	Phone string `json:"phone" validate:"required"`
}

type VerifyRequest struct {
	SessionID string `json:"sessionId" validate:"required"`
	Code      int    `json:"code" validate:"required"`
}

func NewCodeHandler(router *http.ServeMux, deps CodeHandlerDeps) {
	handler := &CodeHandler{
		CodeConfig:  deps.CodeConfig,
		CodeService: deps.CodeService,
	}
	router.HandleFunc("/internal/code/generate", handler.Generate)
	router.HandleFunc("/internal/code/verify", handler.Verify)
	router.HandleFunc("/admin/codes", handler.AdminPage)
}

func (h *CodeHandler) Generate(w http.ResponseWriter, r *http.Request) {
	req, err := req.HandleBody[GenerateRequest](w, r)
	if err != nil {
		return
	}
	sessionID, err := h.CodeService.Generate(req.Phone)
	if err != nil {
		res.Json(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Json(w, map[string]string{"sessionId": sessionID}, http.StatusOK)
}
func (h *CodeHandler) Verify(w http.ResponseWriter, r *http.Request) {
	req, err := req.HandleBody[VerifyRequest](w, r)
	if err != nil {
		return
	}
	phone, err := h.CodeService.Verify(req.SessionID, req.Code)
	if err != nil {
		res.Json(w, err.Error(), http.StatusUnauthorized)
		return
	}
	res.Json(w, map[string]string{"phone": phone}, http.StatusOK)
}

// вот эту хуйню я завайбкодил, ибо с html вообще не помню как работать ))))
func (h *CodeHandler) AdminPage(w http.ResponseWriter, r *http.Request) {
	codes, err := h.CodeService.GetRecentCodes()
	if err != nil {
		http.Error(w, "Ошибка", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<html><head><meta charset="utf-8"><title>Admin</title>
	<style>body{font-family:sans-serif;} table{border-collapse:collapse;width:70%%;} th,td{border:1px solid #ddd;padding:8px;}</style>
	</head><body><h2>Коды</h2><table><tr><th>Телефон</th><th>SessionID</th><th>Код</th><th>До</th></tr>`)

	for _, c := range codes {
		fmt.Fprintf(w, "<tr><td>%s</td><td><small>%s</small></td><td><b>%s</b></td><td>%s</td></tr>",
			c.PhoneNumber, c.SessionID, c.Code, c.ExpiresAt.Format("15:04:05"))
	}
	fmt.Fprintf(w, `</table></body></html>`)
}
