package routes

import (
	"video_streaming/controller"

	"github.com/gin-gonic/gin"
)

func RegisterVideoRoute(router *gin.RouterGroup, controller controller.VideoController) {
	videoRouter := router.Group("/video")
	videoRouter.POST("", controller.UploadVideo)
	videoRouter.GET("/:id/*file", controller.StreamVideo)
}
