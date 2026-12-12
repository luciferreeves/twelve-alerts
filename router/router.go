package router

import (
	historycontroller "alerts/app/daily/controller"
	daily "alerts/app/daily/service"
	rules "alerts/app/rules/controller"
	"alerts/app/rules/service"
	"alerts/middleware"

	"github.com/gin-gonic/gin"
)

func Initialize(registry *service.Registry, history daily.Service) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	application := gin.New()
	application.HandleMethodNotAllowed = true

	middleware.Initialize(application)

	rulesController := rules.Controller{
		Registry: registry,
	}

	dailyController := historycontroller.Controller{
		Registry: registry,
		Daily:    history,
	}

	users := application.Group("/users/:user_id")
	users.POST("/rules", rulesController.Create)
	users.GET("/rules", rulesController.List)
	users.GET("/rules/:rule_id/backtest", dailyController.Backtest)
	users.DELETE("/rules/:rule_id", rulesController.Delete)

	return application
}
