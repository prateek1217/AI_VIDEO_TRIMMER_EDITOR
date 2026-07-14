package main

import (
	"log"
	"net/http"

	"trimengine/internal/api"
	"trimengine/internal/config"
)

func main() {
	cfg := config.Load()
	log.Printf("config loaded: repo_root=%s upload_dir=%s output_dir=%s media_worker=%s text_model_configured=%v",
		cfg.RepoRoot, cfg.UploadDir, cfg.OutputDir, cfg.PythonWorkerURL, cfg.TextAPIKey != "")

	server := api.NewServer(cfg)
	mux := http.NewServeMux()
	api.RegisterRoutes(mux, server)

	addr := ":" + cfg.GoPort
	log.Printf("trim-engine Go server listening on %s", addr)
	if err := http.ListenAndServe(addr, api.LogRequests(mux)); err != nil {
		log.Fatal(err)
	}
}
