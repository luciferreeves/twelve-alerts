package controller

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	daily "alerts/app/daily/service"
	"alerts/app/desk"
	"alerts/app/desk/assets"
	"alerts/app/desk/service"
	"alerts/app/desk/views"
	"alerts/app/rules"
	registry "alerts/app/rules/service"
	"alerts/utils/shortcuts"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Controller struct {
	Registry *registry.Registry
	Daily    daily.Service
	Store    *gorm.DB
}

func (controller Controller) Register(app *gin.Engine) {
	app.StaticFS("/assets", http.FS(assets.Files))
	app.GET("/", controller.Index)
	app.GET("/market", controller.Market)
	app.POST("/market", controller.Market)
	app.GET("/watchlist", controller.Watchlist)

	workspace := app.Group("/desk/:user")
	workspace.GET("", controller.Index)
	workspace.GET("/profile", controller.Profile)
	workspace.GET("/rules", controller.Rules)
	workspace.GET("/activity", controller.Activity)
	workspace.GET("/create", controller.Create)
	workspace.POST("/compose", controller.Compose)
	workspace.POST("/save", controller.Save)
	workspace.GET("/rules/:rule", controller.Detail)
	workspace.DELETE("/rules/:rule", controller.Delete)
	workspace.GET("/rules/:rule/history", controller.Backtest)
}

func render(request *gin.Context, component templ.Component) {
	var output bytes.Buffer
	if renderError := component.Render(request.Request.Context(), &output); renderError != nil {
		shortcuts.Failure(request, fmt.Errorf("render dashboard: %w", renderError))
		return
	}

	request.Header("Cache-Control", "no-store")
	request.Data(http.StatusOK, "text/html; charset=utf-8", output.Bytes())
}

func page(request *gin.Context) desk.Page {
	section := request.DefaultQuery("view", "overview")
	if !slices.Contains([]string{"rules", "activity", "overview"}, section) {
		section = "overview"
	}

	user := request.Param("user")
	if user == "" {
		user = strings.TrimSpace(request.Query("workspace"))
		if invalidUser(user) {
			user, _ = request.Cookie("workspace")
		}
	}

	if invalidUser(user) {
		user = "desk-" + strings.ToLower(rand.Text()[:10])
	}

	return desk.Page{
		User:    user,
		Section: section,
		Search:  request.Query("search"),
		Filter:  request.Query("filter"),
		Updated: time.Now().UTC(),
	}
}

func invalidUser(user string) bool {
	return user == "" || strings.ContainsAny(user, "/?#") || user == "." || user == ".."
}

func (controller Controller) Index(request *gin.Context) {
	data := page(request)
	request.SetCookie("workspace", data.User, 31536000, "/", "", request.Request.TLS != nil, true)
	if request.Query("workspace") != "" {
		request.Header("HX-Push-Url", data.Path())
	}

	controller.show(request, data)
}

func (controller Controller) show(request *gin.Context, data desk.Page) {
	plans := controller.Registry.Plans(data.User)
	if data.Section != "activity" {
		if readError := service.LoadRules(&data, plans); readError != nil {
			shortcuts.Failure(request, readError)
			return
		}
	}

	if data.Section != "rules" && !controller.loadEvents(request, &data, plans) {
		return
	}

	if request.GetHeader("HX-Request") == "true" && request.GetHeader("HX-History-Restore-Request") != "true" {
		render(request, views.Workspace(data))
		return
	}

	render(request, views.Document(data))
}

func (controller Controller) Profile(request *gin.Context) {
	render(request, views.Profile(page(request)))
}

func (controller Controller) Rules(request *gin.Context) {
	data := page(request)
	plans := controller.Registry.Plans(data.User)
	revision := request.Query("revision")
	if revision == service.Revision(plans) {
		request.Status(http.StatusNoContent)
		return
	}

	if readError := service.LoadRules(&data, plans); readError != nil {
		shortcuts.Failure(request, readError)
		return
	}

	if revision != "" {
		render(request, views.Rules(data))
		return
	}

	render(request, views.RuleRows(data))
}

func (controller Controller) Activity(request *gin.Context) {
	data := page(request)
	if controller.loadEvents(request, &data, controller.Registry.Plans(data.User)) {
		render(request, views.Events(data))
	}
}

func (controller Controller) loadEvents(request *gin.Context, data *desk.Page, plans []*rules.Plan) bool {
	events, loadError := service.Events(request.Request.Context(), controller.Store, data.User, plans, data.EventLimit())
	if loadError != nil {
		shortcuts.Failure(request, loadError)
		return false
	}

	data.Events = events
	return true
}
