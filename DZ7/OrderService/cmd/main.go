package main

import (
	"dz7/OrderService/handlers"
	"dz7/OrderService/models"
	"dz7/OrderService/repository"
	"dz7/OrderService/service"
	config "dz7/configs"
	"dz7/pkg/db"
	"dz7/pkg/jwt"
	"log"
	"net/http"
	"strings"
)

func main() {
	cfg := config.LoadOrderConfig()
	if strings.TrimSpace(cfg.JWT) == "" || strings.TrimSpace(cfg.DSN) == "" {
		log.Fatal("JWT and ORDER_DSN are required")
	}

	database := db.Connect(cfg.DSN)
	if err := database.AutoMigrate(&models.Order{}); err != nil {
		log.Fatal("Order migration failed: ", err)
	}

	repo := repository.NewOrderRepo(database)
	orders := service.NewOrderService(repo)
	handler := handlers.NewOrderHandler(orders, jwt.NewJWT(cfg.JWT))
	log.Println("Order server is listening on port 8083")
	log.Fatal(http.ListenAndServe(":8083", handler))
}
