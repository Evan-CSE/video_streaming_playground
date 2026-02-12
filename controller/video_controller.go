package controller

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"video_streaming/service"

	"github.com/gin-gonic/gin"
)

type VideoController interface {
	UploadVideo(ctx *gin.Context)
	StreamVideo(ctx *gin.Context)
}

type videoController struct {
	service service.VideoService
}

func NewVideoController(service service.VideoService) VideoController {
	return &videoController{
		service: service,
	}
}

func (c *videoController) StreamVideo(ctx *gin.Context) {
	idParam := ctx.Param("id")
	fileParam := ctx.Param("file") // This will capture the rest of the path if route is /video/:id/*file

	// If fileParam is empty, redirect to index.m3u8
	if fileParam == "" || fileParam == "/" {
		ctx.Redirect(http.StatusMovedPermanently, "/api/video/"+idParam+"/index.m3u8")
		return
	}

	// Remove leading slash from fileParam
	if len(fileParam) > 0 && fileParam[0] == '/' {
		fileParam = fileParam[1:]
	}

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid video ID"})
		return
	}

	video, err := c.service.GetVideo(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	if video.PlaylistURL == "" {
		ctx.JSON(http.StatusAccepted, gin.H{"message": "Video is processing"})
		return
	}

	dir := filepath.Dir(video.PlaylistURL) // "hls/<filename_no_ext>"
	objectPath := fmt.Sprintf("%s/%s", dir, fileParam)
	object, contentType, err := c.service.StreamFile("videos", objectPath)

	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}
	defer object.Close()

	ctx.Header("Content-Type", contentType)

	_, err = io.Copy(ctx.Writer, object)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to stream video"})
		return
	}
}

func (c *videoController) UploadVideo(ctx *gin.Context) {
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "No file is received"})
		return
	}

	objectName, err := c.service.SaveVideo(file)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save video: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":   "Video uploaded successfully",
		"file_name": objectName,
	})
}
