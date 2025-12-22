package handlers

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/noobconner21/yaktorr/internal/config"
	"github.com/noobconner21/yaktorr/internal/services"
)

type MagnetRequest struct {
	Magnet string `json:"magnet"`
}

// POST /api/add-magnet
func AddMagnetHandler(c *gin.Context) {
	var body MagnetRequest

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	id, err := services.AddMagnetService(body.Magnet)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// POST /api/upload-torrent
func UploadTorrentHandler(c *gin.Context) {
	file, err := c.FormFile("torrent")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Torrent file required"})
		return
	}

	storageDir := "internal/storage/torrents"
	if cfg := config.Current(); cfg != nil && cfg.TorrentStorageDir != "" {
		storageDir = cfg.TorrentStorageDir
	}

	savePath := filepath.Join(storageDir, file.Filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	id, err := services.AddTorrentFileService(savePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// GET /api/status/:id
func StatusHandler(c *gin.Context) {
	id := c.Param("id")

	status, err := services.GetStatusService(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}
