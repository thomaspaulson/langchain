package main

import (
	"log"
	"net/http"

	"simple-crud/internal/user"
)

func main() {
	repo := user.NewInMemoryRepository()
	service := user.NewService(repo)
	handler := user.NewHandler(service)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := ":8080"
	log.Printf("server running on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
