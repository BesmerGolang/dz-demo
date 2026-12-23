package handlers

import (
	"dz7/AuthService/middleware"
	"dz7/OrderService/models"
	"dz7/OrderService/service"
	"dz7/pkg/jwt"
	"dz7/pkg/req"
	"dz7/pkg/res"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type OrderHandler struct {
	orders *service.OrderService
}

type orderItem struct {
	ProductID int64 `json:"productId" validate:"gt=0"`
	Quantity  int   `json:"quantity" validate:"gt=0"`
}

type createOrderRequest struct {
	Items []orderItem `json:"items" validate:"min=1,unique=ProductID,dive"`
}

type orderResponse struct {
	ID        uint        `json:"id"`
	Items     []orderItem `json:"items"`
	Status    string      `json:"status"`
	CreatedAt time.Time   `json:"createdAt"`
	UpdatedAt time.Time   `json:"updatedAt"`
}

func response(order *models.Order) orderResponse {
	items := make([]orderItem, len(order.Items))
	for i, item := range order.Items {
		items[i] = orderItem{ProductID: item.ProductID, Quantity: item.Quantity}
	}
	return orderResponse{
		ID:        order.ID,
		Items:     items,
		Status:    order.Status,
		CreatedAt: order.CreatedAt,
		UpdatedAt: order.UpdatedAt,
	}
}

func NewOrderHandler(orders *service.OrderService, tokens *jwt.JWT) http.Handler {
	h := &OrderHandler{orders: orders}
	router := http.NewServeMux()
	router.HandleFunc("POST /order", withPhone(h.Create))
	router.HandleFunc("GET /order/{id}", withPhone(h.GetByID))
	router.HandleFunc("GET /my-orders", withPhone(h.History))
	return middleware.AuthMiddleware(tokens)(router)
}

func withPhone(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		phone, _ := r.Context().Value(middleware.PhoneKey).(string)
		if strings.TrimSpace(phone) == "" {
			res.Json(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r, phone)
	}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request, phone string) {
	body, err := req.HandleBody[createOrderRequest](w, r)
	if err != nil {
		return
	}
	items := make([]models.OrderItem, len(body.Items))
	for i, item := range body.Items {
		items[i] = models.OrderItem{ProductID: item.ProductID, Quantity: item.Quantity}
	}
	order, err := h.orders.Create(r.Context(), phone, items)
	if err != nil {
		res.Json(w, "Failed to create order", http.StatusInternalServerError)
		return
	}
	res.Json(w, response(order), http.StatusCreated)
}

func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request, phone string) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		res.Json(w, "Invalid order ID", http.StatusBadRequest)
		return
	}
	order, err := h.orders.GetByID(r.Context(), phone, id)
	if err != nil {
		res.Json(w, "Failed to load order", http.StatusInternalServerError)
		return
	}
	if order == nil {
		res.Json(w, "Order not found", http.StatusNotFound)
		return
	}
	res.Json(w, response(order), http.StatusOK)
}

func (h *OrderHandler) History(w http.ResponseWriter, r *http.Request, phone string) {
	orders, err := h.orders.History(r.Context(), phone)
	if err != nil {
		res.Json(w, "Failed to load order history", http.StatusInternalServerError)
		return
	}
	history := make([]orderResponse, len(orders))
	for i := range orders {
		history[i] = response(&orders[i])
	}
	res.Json(w, history, http.StatusOK)
}
