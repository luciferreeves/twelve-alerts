package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"alerts/app/stream"
	"alerts/app/stream/service"
	"alerts/utils/shortcuts"

	"github.com/gin-gonic/gin"
)

type input struct {
	Ticks []struct {
		Symbol    string    `json:"symbol"`
		Price     *float64  `json:"price"`
		Timestamp time.Time `json:"timestamp"`
	} `json:"ticks"`
}

func (body input) parse() ([]stream.Tick, error) {
	if body.Ticks == nil {
		return nil, errors.New("provide a ticks array")
	}

	ticks := make([]stream.Tick, len(body.Ticks))

	for index, entry := range body.Ticks {
		if strings.TrimSpace(entry.Symbol) == "" {
			return nil, fmt.Errorf("ticks[%d]: provide a symbol", index)
		}

		if entry.Price == nil {
			return nil, fmt.Errorf("ticks[%d]: provide a numeric price", index)
		}

		if entry.Timestamp.IsZero() {
			return nil, fmt.Errorf("ticks[%d]: provide an RFC 3339 timestamp", index)
		}

		ticks[index] = stream.Tick{
			Symbol:    entry.Symbol,
			Price:     *entry.Price,
			Timestamp: entry.Timestamp.UTC(),
		}
	}

	return ticks, nil
}

func Ingest(engine *service.Engine) gin.HandlerFunc {
	return func(request *gin.Context) {
		body, valid := shortcuts.Body[input](request)
		if !valid {
			return
		}

		ticks, parseError := body.parse()
		if parseError != nil {
			shortcuts.Reject(request, http.StatusBadRequest, parseError.Error())
			return
		}

		if processError := engine.Process(request.Request.Context(), ticks); processError != nil {
			var outOfOrder service.OutOfOrder
			if errors.As(processError, &outOfOrder) {
				shortcuts.Reject(request, http.StatusBadRequest, outOfOrder.Error())
				return
			}

			shortcuts.Failure(request, processError)
			return
		}

		request.JSON(http.StatusOK, gin.H{
			"accepted": len(ticks),
		})
	}
}
