package api

import (
	"github.com/gin-gonic/gin"
	"github.com/noobconner21/yaktorr/internal/api/handlers"
)

func SetupRouter(authMiddleware gin.HandlerFunc) *gin.Engine {
	router := gin.Default()

	// Serve docs so path works regardless of working directory.
	router.GET("/docs", func(c *gin.Context) {
		c.File(docsPagePath)
	})
	router.GET("/docs/*path", func(c *gin.Context) {
		c.File(docsPagePath)
	})

	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", handlers.RegisterHandler)
		authGroup.POST("/login", handlers.LoginHandler)
	}

	api := router.Group("/api")
	if authMiddleware != nil {
		api.Use(authMiddleware)
	}
	{
		api.POST("/add-magnet", handlers.AddMagnetHandler)
		api.POST("/upload-torrent", handlers.UploadTorrentHandler)
		api.GET("/status/:id", handlers.StatusHandler)
		api.GET("/download/:id", handlers.DownloadHandler)
	}

	return router
}
