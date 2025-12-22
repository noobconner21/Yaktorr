package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/noobconner21/yaktorr/internal/api"
	"github.com/noobconner21/yaktorr/internal/api/middleware"
	"github.com/noobconner21/yaktorr/internal/auth"
	"github.com/noobconner21/yaktorr/internal/config"
	"github.com/noobconner21/yaktorr/internal/core"
)

// @title Yaktorr API
// @version 1.0
// @description Cloud Torrent Downloader API
// @host localhost:8080
// @BasePath /api
func main() {
	// Load .env from project root (two levels up from cmd/server)
	if err := godotenv.Load("../../.env"); err != nil {
		// Fallback: try current directory
		if err := godotenv.Load(); err != nil {
			log.Println("No .env file found, falling back to environment variables")
		}
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	if err := core.InitTorrentClient(cfg.TorrentStorageDir); err != nil {
		log.Fatal("Failed to init torrent client:", err)
	}

	authManager, err := auth.NewManager(cfg)
	if err != nil {
		log.Fatal("Failed to init auth manager:", err)
	}

	r := api.SetupRouter(middleware.RequireAuth(authManager))

	log.Printf("Yaktorr backend running at http://localhost%s\n", cfg.ServerAddress)
	if err := r.Run(cfg.ServerAddress); err != nil {
		log.Fatal("server stopped:", err)
	}
}
