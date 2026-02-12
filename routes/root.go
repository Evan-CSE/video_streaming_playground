package routes

import (
	"net/http"
	"video_streaming/controller"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(videoController controller.VideoController) *gin.Engine {
	route := gin.Default()
	apiRoutes := route.Group("/api")

	apiRoutes.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	RegisterVideoRoute(apiRoutes, videoController)
	return route
}
