package main

import (
	"log"
	"net/http"

	"github.com/Immortal-002/design-platform/backend/internal/api"
)

func main() {
	mux := http.NewServeMux()

	api.RegisterRoutes(mux)

	log.Println("Design Platform API starting on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
