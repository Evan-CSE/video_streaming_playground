package routes

import (
	"net/http"
	"video_streaming/controller"
	"video_streaming/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(videoController controller.VideoController) *gin.Engine {
	route := gin.New() // Use New instead of Default to avoid default logger
	route.Use(gin.Recovery())
	route.Use(middleware.LoggerMiddleware())

	apiRoutes := route.Group("/api")

	apiRoutes.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	RegisterVideoRoute(apiRoutes, videoController)
	return route
}
