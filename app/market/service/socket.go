package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"alerts/utils/numbers"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type Socket struct {
	connection *websocket.Conn
}

type Event struct {
	Kind      string            `json:"event"`
	Status    string            `json:"status"`
	Symbol    string            `json:"symbol"`
	Exchange  string            `json:"exchange"`
	Timestamp int64             `json:"timestamp"`
	Price     any               `json:"price"`
	Arrival   time.Time         `json:"-"`
	Failed    []json.RawMessage `json:"fails"`
}

func (client *Client) Connect(ctx context.Context, address string) (*Socket, error) {
	timeout, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	options := &websocket.DialOptions{
		HTTPHeader: http.Header{
			"X-TD-APIKEY": {client.key},
		},
		HTTPClient: client.http,
	}

	connection, response, dialError := websocket.Dial(timeout, address, options)
	if dialError != nil {
		if response != nil {
			return nil, fmt.Errorf("WebSocket handshake returned %d", response.StatusCode)
		}

		return nil, fmt.Errorf("connect WebSocket: %w", dialError)
	}

	connection.SetReadLimit(4 << 20)
	return &Socket{connection: connection}, nil
}

func (socket *Socket) Send(ctx context.Context, action string, symbols []string) error {
	request := map[string]any{
		"action": action,
	}

	if len(symbols) > 0 {
		request["params"] = map[string]string{
			"symbols": strings.Join(symbols, ","),
		}
	}

	timeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if sendError := wsjson.Write(timeout, socket.connection, request); sendError != nil {
		return fmt.Errorf("send %s: %w", action, sendError)
	}

	return nil
}

func (socket *Socket) Read(ctx context.Context) (Event, error) {
	timeout, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	_, body, readError := socket.connection.Read(timeout)
	if readError != nil {
		return Event{}, fmt.Errorf("read price stream: %w", readError)
	}

	event := Event{
		Arrival: time.Now().UTC(),
	}

	if parseError := json.Unmarshal(body, &event); parseError != nil {
		return Event{}, fmt.Errorf("decode stream event: %w", parseError)
	}

	return event, nil
}

func (event Event) Quote() (float64, time.Time, error) {
	price, valid := numbers.Parse(event.Price)
	if !valid || event.Symbol == "" || event.Timestamp <= 0 {
		return 0, time.Time{}, errors.New("incomplete market quote")
	}

	minute := time.Unix(event.Timestamp, 0).UTC().Truncate(time.Minute)
	return price, minute, nil
}

func (socket *Socket) Close() error {
	return socket.connection.CloseNow()
}
