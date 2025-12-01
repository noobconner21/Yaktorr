package main

import (
	"log"

	"github.com/noobconner21/yaktorr/internal/api"
	"github.com/noobconner21/yaktorr/internal/core"
)

// @title Yaktorr API
// @version 1.0
// @description Cloud Torrent Downloader API
// @host localhost:8080
// @BasePath /api
func main() {

	err := core.InitTorrentClient("internal/storage/torrents")
	if err != nil {
		log.Fatal("Failed to init torrent client:", err)
	}

	r := api.SetupRouter()

	log.Println("Yaktorr backend running at http://localhost:8080")
	r.Run(":8080")
}
