package router

import (
	"alerts/controllers/rules"
	"alerts/middleware"
	service "alerts/services/rules"

	"github.com/gin-gonic/gin"
)

func Initialize(registry *service.Registry) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	application := gin.New()
	application.HandleMethodNotAllowed = true

	middleware.Initialize(application)

	controller := rules.Controller{
		Registry: registry,
	}

	users := application.Group("/users/:user_id")
	users.POST("/rules", controller.Create)
	users.GET("/rules", controller.List)
	users.DELETE("/rules/:rule_id", controller.Delete)

	return application
}
