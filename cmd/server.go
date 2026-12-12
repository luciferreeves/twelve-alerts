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
	closes "alerts/app/daily/worker"
	market "alerts/app/market/service"
	news "alerts/app/news/service"
	rules "alerts/app/rules/service"
	polling "alerts/app/rules/worker"
	stream "alerts/app/stream/service"
	"alerts/app/stream/worker"
	"alerts/config"
	"alerts/database"
	"alerts/router"
	"alerts/utils/logger"

	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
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

	history := daily.Service{
		Client: client,
	}

	engine := &stream.Engine{
		Store:    store,
		Registry: registry,
	}

	server := &http.Server{
		Addr:              net.JoinHostPort(settings.Address, strconv.Itoa(settings.Port)),
		Handler:           router.Initialize(engine, history),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	runContext, cancel := context.WithCancel(parent)
	defer cancel()

	group, ctx := errgroup.WithContext(runContext)
	if client.Enabled() {
		prices := worker.Worker{
			Engine:  engine,
			Client:  client,
			Address: settings.StreamURL,
		}

		candles := polling.Poller{
			Registry: registry,
			Period:   time.Minute,
			Source: closes.Worker{
				Registry: registry,
				Store:    store,
				Daily:    history,
			},
		}

		headlines := polling.Poller{
			Registry: registry,
			Period:   news.Period,
			Source: news.Service{
				Registry: registry,
				Client:   client,
				Store:    store,
			},
		}

		group.Go(func() error {
			return prices.Run(ctx)
		})

		group.Go(func() error {
			return headlines.Run(ctx)
		})

		group.Go(func() error {
			return candles.Run(ctx)
		})
	} else {
		logger.Warnf(LogPrefix, "Set TWELVE_DATA_API_KEY to enable live market data")
	}

	group.Go(func() error {
		client.Prune(ctx)
		return nil
	})

	group.Go(func() error {
		defer cancel()
		return listen(ctx, server)
	})

	return group.Wait()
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
