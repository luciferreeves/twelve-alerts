package router

import (
	alertcontroller "alerts/app/alerts/controller"
	historycontroller "alerts/app/daily/controller"
	daily "alerts/app/daily/service"
	desk "alerts/app/desk/controller"
	rules "alerts/app/rules/controller"
	streamcontroller "alerts/app/stream/controller"
	stream "alerts/app/stream/service"
	"alerts/middleware"
	"alerts/router/schema"

	"github.com/gin-gonic/gin"
)

func Initialize(engine *stream.Engine, history daily.Service) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	application := gin.New()
	application.HandleMethodNotAllowed = true

	middleware.Initialize(application)

	workspace := desk.Controller{
		Registry: engine.Registry,
		Store:    engine.Store,
		Daily:    history,
	}
	workspace.Register(application)

	rulesController := rules.Controller{
		Registry: engine.Registry,
	}

	dailyController := historycontroller.Controller{
		Registry: engine.Registry,
		Daily:    history,
	}

	application.GET("/openapi.json", schema.Handler())
	application.POST("/eval/ticks", streamcontroller.Ingest(engine))

	users := application.Group("/users/:user_id")
	users.GET("/alerts", alertcontroller.List(engine.Store))
	users.POST("/rules", rulesController.Create)
	users.GET("/rules", rulesController.List)
	users.GET("/rules/:rule_id/backtest", dailyController.Backtest)
	users.DELETE("/rules/:rule_id", rulesController.Delete)

	return application
}
