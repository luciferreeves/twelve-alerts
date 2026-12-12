package controller

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"alerts/app/daily/service"
	rules "alerts/app/rules/service"
	"alerts/utils/logger"
	"alerts/utils/shortcuts"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	Registry *rules.Registry
	Daily    service.Service
}

func (controller Controller) Backtest(request *gin.Context) {
	days, parseError := strconv.Atoi(request.DefaultQuery("days", "30"))
	if parseError != nil || days <= 0 || days > math.MaxInt-3 {
		shortcuts.Reject(request, http.StatusBadRequest, "days must be a positive integer")
		return
	}

	plan, findError := controller.Registry.Find(request.Param("user_id"), request.Param("rule_id"))
	if findError != nil {
		shortcuts.Reject(request, http.StatusNotFound, findError.Error())
		return
	}

	alerts, runError := controller.Daily.Backtest(request.Request.Context(), plan, days)
	if errors.Is(runError, service.ErrIntraday) {
		shortcuts.Reject(request, http.StatusBadRequest, runError.Error())
		return
	}

	if runError != nil {
		logger.Errorf("Backtest", "Cannot load daily data for %s: %v", plan.ID, runError)
		shortcuts.Reject(request, http.StatusBadGateway, "daily data unavailable")
		return
	}

	request.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
	})
}
