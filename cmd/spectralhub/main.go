package main

import (
	"log"
	"net/http"
	"os"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/httpapi"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
)

func main() {
	store := repository.NewStore()
	app := service.New(store)
	if err := httpapi.SeedDemo(app); err != nil {
		log.Fatalf("seed demo data: %v", err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := httpapi.New(app)
	log.Printf("spectral calibration hub listening on :%s", port)
	if err := http.ListenAndServe(":"+port, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
