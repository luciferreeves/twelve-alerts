package controller

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"alerts/app/desk"
	"alerts/app/desk/service"
	"alerts/app/desk/views"
	"alerts/utils/collections"

	"github.com/gin-gonic/gin"
)

func watchlist(request *gin.Context) []string {
	saved, _ := request.Cookie("instruments")
	if request.Request.Method == http.MethodPost {
		saved = strings.ToUpper(request.PostForm("symbols"))
	}

	symbols := collections.Unique(desk.Symbols(saved))
	if len(symbols) == 0 {
		symbols = []string{"BTC/USD", "ETH/USD", "SOL/USD", "EUR/USD", "AAPL", "NVDA"}
	}

	if len(symbols) > 10 {
		symbols = symbols[:10]
	}

	if request.Request.Method == http.MethodPost {
		request.SetCookie("instruments", strings.Join(symbols, ","), 31536000, "/", "", request.Request.TLS != nil, true)
	}

	return symbols
}

func (controller Controller) Market(request *gin.Context) {
	symbols := watchlist(request)
	selection := desk.Selection{
		Symbol:  request.DefaultQuery("symbol", symbols[0]),
		Span:    request.DefaultQuery("range", "1D"),
		Candles: request.Query("style") == "candles",
	}

	if !slices.Contains(desk.Ranges, selection.Span) {
		selection.Span = "1D"
	}

	ctx, cancel := context.WithTimeout(request.Request.Context(), 10*time.Second)
	defer cancel()

	chart := service.Chart(ctx, controller.Daily.Client, selection, symbols)
	render(request, views.Market(chart))
}

func (controller Controller) Watchlist(request *gin.Context) {
	render(request, views.Watchlist(strings.Join(watchlist(request), ", ")))
}
