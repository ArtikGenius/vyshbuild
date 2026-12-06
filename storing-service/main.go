package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"vyshbuild/storing-service/internal/handler"
	"vyshbuild/storing-service/internal/repository"
	"vyshbuild/storing-service/internal/service"
)

func main() {
	port := getEnv("PORT", "8081")
	dataDir := getEnv("DATA_DIR", "./data")
	filesDir := filepath.Join(dataDir, "files")

	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	repo, err := repository.NewSQLite(filepath.Join(dataDir, "storing.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}

	h := handler.New(service.New(repo, filesDir))

	log.Printf("storing service started on :%s", port)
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
