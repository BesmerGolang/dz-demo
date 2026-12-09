package main

import (
	"dz7/GenerateService/handlers"
	"dz7/GenerateService/models"
	"dz7/GenerateService/repository"
	"dz7/GenerateService/service"
	config "dz7/configs"
	"dz7/pkg/db"
	"fmt"
	"log"
	"net/http"
)

func main() {
	config := config.LoadCodeConfig()
	db := db.Connect(config.DSN)
	err := db.AutoMigrate(&models.Code{})
	if err != nil {
		log.Fatal("AutoMigrations error", err)
	}
	router := http.NewServeMux()
	codeRepo := repository.NewCodeRepo(db)
	service := service.NewCodeService(codeRepo)
	handlers.NewCodeHandler(router, handlers.CodeHandlerDeps{
		CodeConfig:  config,
		CodeService: service,
	})
	server := http.Server{
		Addr:    ":8082",
		Handler: router,
	}
	fmt.Println("Code server is listening on port 8082")
	server.ListenAndServe()
}
