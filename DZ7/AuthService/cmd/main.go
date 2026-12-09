package main

import (
	"dz7/AuthService/external"
	"dz7/AuthService/handlers"
	"dz7/AuthService/middleware"
	"dz7/pkg/jwt"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}
	jwtSecret := os.Getenv("JWT")
	jwt := jwt.NewJWT(jwtSecret)
	generateServiceURL := "http://localhost:8082"
	apiKey := os.Getenv("API_KEY")
	codeClient := external.NewCodeClient(generateServiceURL, apiKey)
	authHandler := handlers.NewAuthHandler(codeClient, jwt)
	router := http.NewServeMux()
	router.HandleFunc("/auth/register", authHandler.Register)
	router.HandleFunc("/auth/login", authHandler.Login)
	meHandler := http.HandlerFunc(authHandler.Me)
	router.Handle("/auth/me", middleware.AuthMiddleware(jwt)(meHandler))
	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}
	fmt.Println("Auth server is listening on port 8081")
	server.ListenAndServe()
}
