package controller

import (
	"errors"
	"strconv"

	daily "alerts/app/daily/service"
	"alerts/app/desk"
	"alerts/app/desk/views"
	"alerts/app/rules"
	registry "alerts/app/rules/service"
	"alerts/utils/shortcuts"

	"github.com/gin-gonic/gin"
)

func (controller Controller) rule(request *gin.Context, data desk.Page) (*rules.Plan, bool) {
	plan, findError := controller.Registry.Find(data.User, request.Param("rule"))
	if findError != nil {
		render(request, views.Message("This rule is no longer active."))
		return nil, false
	}

	return plan, true
}

func (controller Controller) Detail(request *gin.Context) {
	data := page(request)
	plan, found := controller.rule(request, data)
	if !found {
		return
	}

	card, parseError := desk.Describe(plan)
	if parseError != nil {
		shortcuts.Failure(request, parseError)
		return
	}

	render(request, views.Detail(data, card))
}

func (controller Controller) Backtest(request *gin.Context) {
	data := page(request)
	plan, found := controller.rule(request, data)
	if !found {
		return
	}

	days, parseError := strconv.Atoi(request.DefaultQuery("days", "30"))
	if parseError != nil || days < 1 || days > 365 {
		render(request, views.Message("Choose a range between 1 and 365 trading days."))
		return
	}

	results, runError := controller.Daily.Backtest(request.Request.Context(), plan, days)
	if errors.Is(runError, daily.ErrIntraday) {
		render(request, views.Message(runError.Error()))
		return
	}
	if runError != nil {
		render(request, views.Message("Historical prices are unavailable. Please try again shortly."))
		return
	}

	render(request, views.Backtest(results, days))
}

func (controller Controller) Delete(request *gin.Context) {
	data := page(request)
	deleteError := controller.Registry.Delete(request.Request.Context(), data.User, request.Param("rule"))
	if deleteError != nil && !errors.Is(deleteError, registry.ErrMissing) {
		shortcuts.Failure(request, deleteError)
		return
	}

	controller.updated(request, data, "Rule removed")
}
