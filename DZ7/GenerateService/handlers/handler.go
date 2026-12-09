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
	Phone string `json:"phone" validate:"required"`
	Code  string `json:"code" validate:"required"`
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
	err = h.CodeService.Generate(req.Phone)
	if err != nil {
		res.Json(w, err.Error(), http.StatusInternalServerError)
	}
	res.Json(w, "Code has been send", http.StatusOK)
}
func (h *CodeHandler) Verify(w http.ResponseWriter, r *http.Request) {
	req, err := req.HandleBody[VerifyRequest](w, r)
	if err != nil {
		return
	}
	err = h.CodeService.Verify(req.Phone, req.Code)
	if err != nil {
		res.Json(w, err.Error(), http.StatusUnauthorized)
		return
	}
	res.Json(w, "Sucsessful verification", http.StatusOK)
}

// вот эту хуйню я завайбкодил, ибо с html вообще не помню как работать ))))
func (h *CodeHandler) AdminPage(w http.ResponseWriter, r *http.Request) {
	codes, err := h.CodeService.GetRecentCodes()
	if err != nil {
		res.Json(w, err.Error(), http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<html>
	<head>
		<meta charset="utf-8">
		<title>Admin Panel - OTP Codes</title>
		<style>
			body { font-family: Arial, sans-serif; margin: 20px; background-color: #f4f4f9; }
			table { border-collapse: collapse; width: 60%%; background-color: white; box-shadow: 0 1px 3px rgba(0,0,0,0.2); }
			th, td { border: 1px solid #ddd; padding: 12px; text-align: left; }
			th { background-color: #007bff; color: white; }
			tr:nth-child(even) { background-color: #f2f2f2; }
		</style>
	</head>
	<body>
		<h2>Последние полученные коды юзеров</h2>
		<table>
			<tr>
				<th>Телефон</th>
				<th>Код</th>
				<th>Действует до</th>
				<th>Попытки</th>
			</tr>`)
	for _, c := range codes {
		expiresTime := c.ExpiresAt.Format("15:04:05")
		fmt.Fprintf(w, "<tr><td>%s</td><td><b>%s</b></td><td>%s</td><td>%d</td></tr>",
			c.PhoneNumber,
			c.Code,
			expiresTime,
			c.Attempts,
		)
	}
	fmt.Fprintf(w, `</table></body></html>`)
}
