package main

import (
	"log"
	"net/http"
	"os"

	"vyshbuild/gateway/internal/clients"
	"vyshbuild/gateway/internal/handler"
)

func main() {
	port := getEnv("PORT", "8080")
	storingURL := getEnv("STORING_URL", "http://localhost:8081")
	analysisURL := getEnv("ANALYSIS_URL", "http://localhost:8082")

	h := handler.New(
		clients.NewStoringClient(storingURL),
		clients.NewAnalysisClient(analysisURL),
	)

	log.Printf("gateway started on :%s", port)
	if err := http.ListenAndServe(":"+port, h.Routes()); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
