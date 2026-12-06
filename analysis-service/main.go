package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"vyshbuild/analysis-service/internal/handler"
	"vyshbuild/analysis-service/internal/repository"
	"vyshbuild/analysis-service/internal/service"
	"vyshbuild/analysis-service/internal/storeclient"
)

func main() {
	port := getEnv("PORT", "8082")
	dataDir := getEnv("DATA_DIR", "./data")
	storingURL := getEnv("STORING_URL", "http://localhost:8081")

	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	repo, err := repository.NewSQLite(filepath.Join(dataDir, "analysis.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}

	h := handler.New(service.New(repo, storeclient.New(storingURL)))

	log.Printf("analysis service started on :%s", port)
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
