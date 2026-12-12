package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	daily "alerts/app/daily/service"
	market "alerts/app/market/service"
	rules "alerts/app/rules/service"
	"alerts/config"
	"alerts/database"
	"alerts/router"
	"alerts/utils/logger"

	"github.com/spf13/cobra"
)

const LogPrefix = "Server"

func serve(command *cobra.Command, arguments []string) (result error) {
	settings, loadError := config.Load()
	if loadError != nil {
		return loadError
	}

	logger.SetDebug(settings.Debug)

	store, openError := database.Open(settings.StatePath())
	if openError != nil {
		return openError
	}

	handle, poolError := store.DB()
	if poolError != nil {
		return fmt.Errorf("access storage: %w", poolError)
	}
	defer func() {
		result = errors.Join(result, handle.Close())
	}()

	parent := command.Context()
	registry, restoreError := rules.Restore(parent, store)
	if restoreError != nil {
		return restoreError
	}

	client := market.New(settings, store)
	go client.Prune(parent)
	history := daily.Service{
		Client: client,
	}

	server := &http.Server{
		Addr:              net.JoinHostPort(settings.Address, strconv.Itoa(settings.Port)),
		Handler:           router.Initialize(registry, history),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	return listen(parent, server)
}

func listen(parent context.Context, server *http.Server) error {
	listener, listenError := net.Listen("tcp", server.Addr)
	if listenError != nil {
		return fmt.Errorf("listen on %s: %w", server.Addr, listenError)
	}

	finished := make(chan error, 1)
	go func() {
		finished <- server.Serve(listener)
	}()

	logger.Infof(LogPrefix, "Listening on %s", listener.Addr())

	select {
	case serveError := <-finished:
		return fmt.Errorf("serve API: %w", serveError)
	case <-parent.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		return server.Shutdown(shutdown)
	}
}
