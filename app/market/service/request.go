package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	repository "alerts/app/market/repository"
	"alerts/utils/logger"
)

type ResponseError struct {
	Code int
}

func (failure ResponseError) Error() string {
	return fmt.Sprintf("Twelve Data returned %d", failure.Code)
}

func missingData(failure error) bool {
	return errors.Is(failure, ResponseError{Code: http.StatusNotFound}) ||
		errors.Is(failure, ResponseError{Code: http.StatusBadRequest})
}

func (client *Client) request(ctx context.Context, path string) ([]byte, error) {
	for {
		minute := time.Now().UTC().Truncate(time.Minute)
		available, budgetError := repository.Reserve(ctx, client.store, minute, CreditsPerMinute)
		if budgetError != nil {
			return nil, budgetError
		}

		if available {
			body, requestError := client.get(ctx, path)
			if !errors.Is(requestError, ResponseError{Code: http.StatusTooManyRequests}) {
				return body, requestError
			}

			if recordError := repository.Exhaust(ctx, client.store, minute, CreditsPerMinute); recordError != nil {
				return nil, recordError
			}

			logger.Warnf(LogPrefix, "Provider credits exhausted, waiting for the next minute")
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Until(minute.Add(time.Minute))):
		}
	}
}

func (client *Client) get(ctx context.Context, path string) ([]byte, error) {
	request, buildError := http.NewRequestWithContext(ctx, http.MethodGet, client.base+path, nil)
	if buildError != nil {
		return nil, fmt.Errorf("build market request: %w", buildError)
	}

	request.Header.Set("Authorization", "apikey "+client.key)

	response, sendError := client.http.Do(request)
	if sendError != nil {
		return nil, fmt.Errorf("send market request: %w", sendError)
	}

	body, readError := io.ReadAll(response.Body)
	if bodyError := errors.Join(readError, response.Body.Close()); bodyError != nil {
		return nil, fmt.Errorf("read market response: %w", bodyError)
	}

	if response.StatusCode != http.StatusOK {
		return nil, ResponseError{Code: response.StatusCode}
	}

	var envelope struct {
		Code   int    `json:"code"`
		Status string `json:"status"`
	}

	if decodeError := json.Unmarshal(body, &envelope); decodeError != nil {
		return nil, fmt.Errorf("decode market response: %w", decodeError)
	}

	if envelope.Status == "error" || envelope.Code >= 400 {
		return nil, ResponseError{Code: envelope.Code}
	}

	return body, nil
}
