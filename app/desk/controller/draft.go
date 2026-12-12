package controller

import (
	"errors"

	"alerts/app/desk"
	"alerts/app/desk/service"
	"alerts/app/desk/views"
	registry "alerts/app/rules/service"
	"alerts/utils/shortcuts"

	"github.com/gin-gonic/gin"
)

func (controller Controller) Create(request *gin.Context) {
	draft := desk.NewDraft(page(request), request.Query("preset"), request.DefaultQuery("symbol", "BTC/USD"), request.Query("price"))
	render(request, views.Create(draft))
}

func (controller Controller) Compose(request *gin.Context) {
	draft, parseError := readDraft(request)
	if parseError != nil {
		draft.Error = parseError.Error()
	}

	render(request, views.Create(draft))
}

func readDraft(request *gin.Context) (desk.Draft, error) {
	if parseError := request.Request.ParseForm(); parseError != nil {
		return desk.Draft{Page: page(request)}, parseError
	}

	return service.Draft(page(request), request.Request.PostForm)
}

func (controller Controller) Save(request *gin.Context) {
	draft, parseError := readDraft(request)
	if parseError != nil {
		draft.Error = parseError.Error()
		render(request, views.Create(draft))
		return
	}

	definition, buildError := draft.Definition()
	if buildError != nil {
		draft.Error = buildError.Error()
		render(request, views.Create(draft))
		return
	}

	_, createError := controller.Registry.Create(request.Request.Context(), draft.User, definition)
	if createError != nil {
		var invalid registry.Invalid
		if !errors.As(createError, &invalid) {
			shortcuts.Failure(request, createError)
			return
		}

		draft.Error = invalid.Error()
		render(request, views.Create(draft))
		return
	}

	controller.updated(request, draft.Page, "Rule activated")
}

func (controller Controller) updated(request *gin.Context, data desk.Page, message string) {
	request.Header("HX-Retarget", "#workspace")
	request.Header("HX-Reswap", "outerHTML")
	request.Header("HX-Trigger-After-Swap", `{"saved":"`+message+`"}`)
	controller.show(request, data)
}
