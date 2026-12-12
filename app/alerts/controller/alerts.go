package controller

import (
	"net/http"
	"time"

	"alerts/app/alerts/repository"
	"alerts/utils/shortcuts"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func List(store *gorm.DB) gin.HandlerFunc {
	return func(request *gin.Context) {
		var since time.Time

		if value := request.Query("since"); value != "" {
			timestamp, parseError := time.Parse(time.RFC3339Nano, value)
			if parseError != nil {
				shortcuts.Reject(request, http.StatusBadRequest, "since must be an RFC 3339 timestamp")
				return
			}

			since = timestamp
		}

		records, findError := repository.List(request.Request.Context(), store, request.Param("user_id"), since)
		if findError != nil {
			shortcuts.Failure(request, findError)
			return
		}

		request.JSON(http.StatusOK, gin.H{
			"alerts": records,
		})
	}
}
