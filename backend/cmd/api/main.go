package main

import (
	"log"
	"net/http"

	"github.com/Immortal-002/design-platform/backend/internal/api"
)

func main() {
	mux := http.NewServeMux()

	api.RegisterRoutes(mux)

	log.Println("Design Platform API starting on :6060")

	if err := http.ListenAndServe(":6060", mux); err != nil {
		log.Fatal(err)
	}
}
