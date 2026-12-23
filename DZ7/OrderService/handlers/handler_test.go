package handlers_test

import (
	"crypto/rand"
	"dz7/OrderService/handlers"
	"dz7/OrderService/models"
	"dz7/OrderService/repository"
	"dz7/OrderService/service"
	"dz7/pkg/jwt"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func bearer(t *testing.T, tokens *jwt.JWT, phone string) string {
	t.Helper()
	token, err := tokens.Create(phone)
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + token
}

func request(t *testing.T, handler http.Handler, method, path, auth, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, want)
	}
	return w
}

func TestOrdersRequireJWT(t *testing.T) {
	tokens := jwt.NewJWT(rand.Text())
	handler := handlers.NewOrderHandler(nil, tokens)
	expired, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.MapClaims{
		"phone": "111", "exp": 1,
	}).SignedString([]byte(tokens.Secret))
	if err != nil {
		t.Fatal(err)
	}
	for name, auth := range map[string]string{
		"missing":         "",
		"malformed":       "Bearer invalid",
		"wrong signature": bearer(t, jwt.NewJWT(rand.Text()), "111"),
		"expired":         "Bearer " + expired,
		"blank phone":     bearer(t, tokens, "  "),
	} {
		t.Run(name, func(t *testing.T) {
			request(t, handler, "POST", "/orders", auth, `{"productId":7,"quantity":2}`, 401)
			request(t, handler, "GET", "/orders/1", auth, "", 401)
			request(t, handler, "GET", "/orders", auth, "", 401)
		})
	}
}

func TestInvalidOrderInput(t *testing.T) {
	tokens := jwt.NewJWT(rand.Text())
	handler := handlers.NewOrderHandler(nil, tokens)
	auth := bearer(t, tokens, "111")
	request(t, handler, "POST", "/orders", auth, `{`, 400)
	request(t, handler, "POST", "/orders", auth, `{"quantity":2}`, 422)
	request(t, handler, "POST", "/orders", auth, `{"productId":7,"quantity":0}`, 422)
	request(t, handler, "GET", "/orders/0", auth, "", 400)
	request(t, handler, "GET", "/orders/abc", auth, "", 400)
}

func TestOrderOwnership(t *testing.T) {
	dsn := os.Getenv("TEST_ORDER_DSN")
	if dsn == "" {
		t.Skip("set TEST_ORDER_DSN to run the PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal("cannot connect to the test database")
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx := db.Begin()
	defer tx.Rollback()
	if err := tx.Exec("SET LOCAL search_path TO pg_temp").Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.AutoMigrate(&models.Order{}); err != nil {
		t.Fatal(err)
	}

	tokens := jwt.NewJWT(rand.Text())
	handler := handlers.NewOrderHandler(service.NewOrderService(repository.NewOrderRepo(tx)), tokens)
	alice := bearer(t, tokens, "111")
	bob := bearer(t, tokens, "222")
	type order struct {
		ID        uint   `json:"id"`
		ProductID int64  `json:"productId"`
		Quantity  int    `json:"quantity"`
		Status    string `json:"status"`
	}
	create := func(auth, body string) order {
		t.Helper()
		w := request(t, handler, "POST", "/orders", auth, body, 201)
		var result order
		if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	first := create(alice, `{"productId":7,"quantity":2,"phone":"222","phoneNumber":"222","status":"paid"}`)
	if first.ID == 0 || first.ProductID != 7 || first.Quantity != 2 || first.Status != "created" {
		t.Fatalf("unexpected order: %+v", first)
	}
	path := fmt.Sprintf("/orders/%d", first.ID)
	request(t, handler, "GET", path, bob, "", 404)
	request(t, handler, "GET", "/orders/999", alice, "", 404)
	if w := request(t, handler, "GET", "/orders", bob, "", 200); strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatal("another user's order appeared in empty history")
	}

	if err := tx.Model(&models.Order{}).Where("id = ?", first.ID).Update("status", "shipped").Error; err != nil {
		t.Fatal(err)
	}
	w := request(t, handler, "GET", path, alice, "", 200)
	var tracked order
	if err := json.NewDecoder(w.Body).Decode(&tracked); err != nil {
		t.Fatal(err)
	}
	first.Status = "shipped"
	if tracked != first {
		t.Fatalf("tracking returned %+v, want %+v", tracked, first)
	}
	create(bob, `{"productId":8,"quantity":1}`)
	second := create(alice, `{"productId":9,"quantity":3}`)
	w = request(t, handler, "GET", "/orders?phone=222", alice, "", 200)
	var history []order
	if err := json.NewDecoder(w.Body).Decode(&history); err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0] != second || history[1] != first {
		t.Fatalf("expected only Alice's orders, newest first; got %+v", history)
	}
}
