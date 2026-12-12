package rules

import (
	"errors"
	"net/http"

	"alerts/models"
	"alerts/services/daily"
	service "alerts/services/rules"
	"alerts/utils/shortcuts"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	Registry *service.Registry
	Daily    daily.Service
}

func (controller Controller) Create(request *gin.Context) {
	definition, valid := shortcuts.Body[models.Definition](request)
	if !valid {
		return
	}

	identifier, createError := controller.Registry.Create(request.Request.Context(), request.Param(UserParameter), definition)
	if createError != nil {
		respondError(request, createError)
		return
	}

	request.JSON(http.StatusCreated, gin.H{
		"rule_id": identifier,
	})
}

func (controller Controller) List(request *gin.Context) {
	records := controller.Registry.List(request.Param(UserParameter))

	request.JSON(http.StatusOK, gin.H{
		"rules": records,
	})
}

func (controller Controller) Delete(request *gin.Context) {
	userID := request.Param(UserParameter)
	ruleID := request.Param(RuleParameter)

	if deleteError := controller.Registry.Delete(request.Request.Context(), userID, ruleID); deleteError != nil {
		respondError(request, deleteError)
		return
	}

	request.Status(http.StatusNoContent)
}

func respondError(request *gin.Context, failure error) {
	var invalid service.Invalid

	switch {
	case errors.As(failure, &invalid):
		shortcuts.Reject(request, http.StatusBadRequest, invalid.Error())
	case errors.Is(failure, service.ErrMissing):
		shortcuts.Reject(request, http.StatusNotFound, failure.Error())
	default:
		shortcuts.Failure(request, failure)
	}
}
