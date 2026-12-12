package shortcuts

import (
	"net/http"

	"alerts/utils/logger"
	"alerts/utils/payload"

	"github.com/gin-gonic/gin"
)

func Body[T any](request *gin.Context) (T, bool) {
	body, parseError := payload.Decode[T](request.Request.Body)
	if parseError != nil {
		Reject(request, http.StatusBadRequest, parseError.Error())
		return body, false
	}

	return body, true
}

func Reject(request *gin.Context, status int, message string) {
	request.AbortWithStatusJSON(status, gin.H{
		"error": message,
	})
}

func Failure(request *gin.Context, failure error) {
	logger.Errorf("HTTP", "%s %s failed: %v", request.Request.Method, request.FullPath(), failure)
	Reject(request, http.StatusInternalServerError, "could not complete request")
}
