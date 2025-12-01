package handlers

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/noobconner21/yaktorr/internal/services"
)

// Download ZIP file
func DownloadHandler(c *gin.Context) {
	id := c.Param("id")

	// Get the downloaded folder path
	folderPath, err := services.GetTorrentDownloadPath(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Zip the folder
	zipPath, err := services.CreateZipFromFolder(folderPath, filepath.Base(folderPath))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to zip"})
		return
	}

	c.File(zipPath)
}
