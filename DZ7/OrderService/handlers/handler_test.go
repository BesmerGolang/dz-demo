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
	"slices"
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
			request(t, handler, "POST", "/order", auth, `{"items":[{"productId":7,"quantity":2}]}`, 401)
			request(t, handler, "GET", "/order/1", auth, "", 401)
			request(t, handler, "GET", "/my-orders", auth, "", 401)
		})
	}
}

func TestInvalidOrderInput(t *testing.T) {
	tokens := jwt.NewJWT(rand.Text())
	handler := handlers.NewOrderHandler(nil, tokens)
	auth := bearer(t, tokens, "111")
	request(t, handler, "POST", "/order", auth, `{`, 400)
	for _, body := range []string{
		`{}`,
		`{"items":[]}`,
		`{"items":[{"quantity":1}]}`,
		`{"items":[{"productId":7,"quantity":2},{"productId":8,"quantity":0}]}`,
		`{"items":[{"productId":7,"quantity":2},{"productId":7,"quantity":1}]}`,
	} {
		request(t, handler, "POST", "/order", auth, body, 422)
	}
	request(t, handler, "GET", "/order/0", auth, "", 400)
	request(t, handler, "GET", "/order/abc", auth, "", 400)
}

func testDatabase(t *testing.T) *gorm.DB {
	t.Helper()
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
	t.Cleanup(func() { pool.Close() })
	tx := db.Begin()
	t.Cleanup(func() { tx.Rollback() })
	// Для повторного AutoMigrate нужна именованная схема, видимая через current_schema().
	schema := "order_test_" + rand.Text()
	if err := tx.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("SET LOCAL search_path TO " + schema).Error; err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestOrderOwnership(t *testing.T) {
	tx := testDatabase(t)
	if err := repository.Migrate(tx); err != nil {
		t.Fatal(err)
	}

	tokens := jwt.NewJWT(rand.Text())
	handler := handlers.NewOrderHandler(service.NewOrderService(repository.NewOrderRepo(tx)), tokens)
	alice := bearer(t, tokens, "111")
	bob := bearer(t, tokens, "222")
	type item struct {
		ProductID int64 `json:"productId"`
		Quantity  int   `json:"quantity"`
	}
	type order struct {
		ID     uint   `json:"id"`
		Items  []item `json:"items"`
		Status string `json:"status"`
	}
	equal := func(a, b order) bool {
		return a.ID == b.ID && a.Status == b.Status && slices.Equal(a.Items, b.Items)
	}
	create := func(auth, body string) order {
		t.Helper()
		w := request(t, handler, "POST", "/order", auth, body, 201)
		var result order
		if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	first := create(alice, `{"items":[{"productId":9,"quantity":2},{"productId":7,"quantity":1}],
		"userId":222,"phone":"222","phoneNumber":"222","status":"paid"}`)
	if first.ID == 0 || !slices.Equal(first.Items, []item{{9, 2}, {7, 1}}) || first.Status != "created" {
		t.Fatalf("unexpected order: %+v", first)
	}
	path := fmt.Sprintf("/order/%d", first.ID)
	request(t, handler, "GET", path, bob, "", 404)
	request(t, handler, "GET", "/order/999", alice, "", 404)
	if w := request(t, handler, "GET", "/my-orders", bob, "", 200); strings.TrimSpace(w.Body.String()) != "[]" {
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
	if !equal(tracked, first) {
		t.Fatalf("tracking returned %+v, want %+v", tracked, first)
	}
	create(bob, `{"items":[{"productId":7,"quantity":4}]}`)
	second := create(alice, `{"items":[{"productId":9,"quantity":3}]}`)
	request(t, handler, "GET", path, bob, "", 404)
	w = request(t, handler, "GET", "/my-orders?phone=222", alice, "", 200)
	var history []order
	if err := json.NewDecoder(w.Body).Decode(&history); err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || !equal(history[0], second) || !equal(history[1], first) {
		t.Fatalf("expected only Alice's orders, newest first; got %+v", history)
	}
	var products []int64
	if err := tx.Model(&models.Product{}).Order("id").Pluck("id", &products).Error; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(products, []int64{7, 9}) {
		t.Fatalf("expected two shared products, got %v", products)
	}
}

func TestOrderRollback(t *testing.T) {
	tx := testDatabase(t)
	if err := repository.Migrate(tx); err != nil {
		t.Fatal(err)
	}
	// Проверяем ограничение БД в обход HTTP-валидации: вторая позиция не сохранится.
	order := &models.Order{
		User:   models.User{PhoneNumber: "111"},
		Status: "created",
		Items:  []models.OrderItem{{ProductID: 7, Quantity: 1}, {ProductID: 8, Quantity: 0}},
	}
	if err := repository.NewOrderRepo(tx).Create(t.Context(), order); err == nil {
		t.Fatal("invalid quantity accepted")
	}
	for _, model := range []any{&models.User{}, &models.Product{}, &models.Order{}, &models.OrderItem{}} {
		var count int64
		if err := tx.Model(model).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("failed order left %d rows in %T", count, model)
		}
	}
}

func TestMigrateSingleProductOrders(t *testing.T) {
	tx := testDatabase(t)
	if err := tx.Exec(`CREATE TABLE orders (
		id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
		phone_number text NOT NULL, product_id bigint NOT NULL, quantity bigint NOT NULL, status text NOT NULL
	)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec(`INSERT INTO orders (phone_number, product_id, quantity, status)
		VALUES ('111', 7, 2, 'shipped'), ('111', 7, 3, 'created'), ('222', 7, 4, 'created')`).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := repository.Migrate(tx); err != nil {
			t.Fatal(err)
		}
	}
	repo := repository.NewOrderRepo(tx)
	orders, err := repo.History(t.Context(), "111")
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 2 || orders[0].UserID == 0 || orders[0].UserID != orders[1].UserID ||
		orders[1].ID != 1 || orders[1].Status != "shipped" || len(orders[1].Items) != 1 ||
		orders[1].Items[0].ProductID != 7 || orders[1].Items[0].Quantity != 2 {
		t.Fatalf("legacy orders lost or mixed: %+v", orders)
	}
	other, err := repo.GetByID(t.Context(), "222", 3)
	if err != nil || other == nil || other.UserID == orders[0].UserID || len(other.Items) != 1 || other.Items[0].Quantity != 4 {
		t.Fatalf("wrong owner or items after migration: %+v, %v", other, err)
	}
	fresh := &models.Order{
		User:   models.User{PhoneNumber: "111"},
		Status: "created",
		Items:  []models.OrderItem{{ProductID: 7, Quantity: 5}, {ProductID: 9, Quantity: 1}},
	}
	if err := repo.Create(t.Context(), fresh); err != nil {
		t.Fatal(err)
	}
}
