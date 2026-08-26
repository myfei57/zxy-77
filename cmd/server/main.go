package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := envOr("PORT", "8080")
	dataDir := envOr("DATA_DIR", "data")
	webRoot := envOr("WEB_ROOT", "web")
	app := buildApp(dataDir, webRoot)
	defer saveBoot(app.Store, filepath.Join(dataDir, "snapshot.json"))
	defer flushAudit(app.Store, app.Audit)
	server := &http.Server{Addr: ":" + port, Handler: app.Router()}
	log.Printf("cranefleet control service listening on port %s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func envOr(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
