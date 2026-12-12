package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"alerts/app/market"
	repository "alerts/app/market/repository"
	"alerts/app/rules"
	"alerts/config"

	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
)

type Client struct {
	store   *gorm.DB
	base    string
	key     string
	http    *http.Client
	pending singleflight.Group
	slots   chan struct{}
}

type Expiry func(time.Time, []byte) time.Time

var errCanceledOwner = errors.New("owner of shared market request canceled")

func New(settings config.Settings, store *gorm.DB) *Client {
	transport := &http.Client{
		Timeout: RequestTimeout,
		CheckRedirect: func(request *http.Request, previous []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return &Client{
		store: store,
		base:  strings.TrimRight(settings.RESTURL, "/"),
		key:   settings.APIKey,
		http:  transport,
		slots: make(chan struct{}, MaxConcurrentRequests),
	}
}

func (client *Client) Enabled() bool {
	return client.key != ""
}

func (client *Client) Fetch(ctx context.Context, endpoint, symbol string, parameters url.Values, expires Expiry) ([]byte, error) {
	if !client.Enabled() {
		return nil, errors.New("missing TWELVE_DATA_API_KEY")
	}

	if rules.IsEvaluation(symbol) {
		return nil, errors.New("EVAL symbols have no provider history")
	}

	query := url.Values{
		"symbol": {symbol},
	}

	maps.Copy(query, parameters)

	path := "/" + endpoint + "?" + query.Encode()
	body, loadError := client.shared(ctx, path, expires)
	if loadError != nil {
		return nil, fmt.Errorf("fetch %s for %s: %w", endpoint, symbol, loadError)
	}

	return body, nil
}

func (client *Client) shared(ctx context.Context, path string, expires Expiry) ([]byte, error) {
	for ctx.Err() == nil {
		results := client.pending.DoChan(path, func() (any, error) {
			body, loadError := client.load(ctx, path, expires)
			if loadError != nil && ctx.Err() != nil {
				return nil, errCanceledOwner
			}

			return body, loadError
		})

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case result := <-results:
			if errors.Is(result.Err, errCanceledOwner) {
				continue
			}
			if result.Err != nil {
				return nil, result.Err
			}

			return result.Val.([]byte), nil
		}
	}

	return nil, ctx.Err()
}

func (client *Client) load(ctx context.Context, path string, expires Expiry) ([]byte, error) {
	cached, readError := repository.Cached(ctx, client.store, path)
	if readError != nil {
		return nil, readError
	}

	if cached != nil {
		if cached.Status != 0 {
			return nil, ResponseError{Code: cached.Status}
		}

		return cached.Body, nil
	}

	select {
	case client.slots <- struct{}{}:
		defer func() {
			<-client.slots
		}()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	body, requestError := client.request(ctx, path)
	if requestError != nil && !missingData(requestError) {
		return nil, requestError
	}

	now := time.Now().UTC()
	response := &market.Response{
		Key:       path,
		Body:      body,
		ExpiresAt: expires(now, body).UTC(),
	}

	var failure ResponseError
	if errors.As(requestError, &failure) {
		response.Status = failure.Code
		response.ExpiresAt = now.Add(time.Hour)
	}

	if saveError := repository.Cache(ctx, client.store, response); saveError != nil {
		return nil, saveError
	}

	return body, requestError
}
