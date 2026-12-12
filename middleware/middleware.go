package middleware

import (
	"net/http"
	"time"

	"alerts/utils/logger"
	"alerts/utils/shortcuts"

	"github.com/gin-gonic/gin"
)

func Initialize(application *gin.Engine) {
	application.Use(recoverRequest, access)

	application.NoRoute(func(request *gin.Context) {
		shortcuts.Reject(request, http.StatusNotFound, "route not found")
	})

	application.NoMethod(func(request *gin.Context) {
		shortcuts.Reject(request, http.StatusMethodNotAllowed, "method not allowed")
	})
}

func recoverRequest(request *gin.Context) {
	defer func() {
		if failure := recover(); failure != nil {
			logger.Errorf("HTTP", "recovered %T on %s", failure, request.FullPath())
			shortcuts.Reject(request, http.StatusInternalServerError, "internal error")
		}
	}()

	request.Next()
}

func access(request *gin.Context) {
	started := time.Now()
	request.Next()

	logger.Debugf("HTTP", "%s %s %d %s", request.Request.Method, request.FullPath(), request.Writer.Status(), time.Since(started))
}
