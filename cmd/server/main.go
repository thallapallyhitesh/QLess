package main

import (
	"fmt"
	"log"
	"net/http"

	"QueueLess/internals/config"
	"QueueLess/internals/database"
	"QueueLess/internals/handlers"
	"QueueLess/internals/repository"
	"QueueLess/internals/routes"
	"QueueLess/internals/services"
)
func main() {

	cfg := config.Load()

	db, err := database.ConnectPostgresDB(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewRepository(db)

	service := services.NewServices(repo)

	handler := handlers.New(service)

	router := routes.Register(handler, cfg.JWTSecret)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	fmt.Println(cfg)

	log.Println("Server started on :" + cfg.Port)

	err = server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}