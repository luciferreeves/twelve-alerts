package commands

import (
	"context"
	"os/signal"
	"syscall"

	"alerts/utils/logger"

	"github.com/spf13/cobra"
)

func Execute() {
	parent, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	command := &cobra.Command{
		Use:           "alerts",
		Short:         "Start the market alert engine",
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE:          serve,
	}

	if runError := command.ExecuteContext(parent); runError != nil {
		logger.Fatalf(LogPrefix, "Startup failed: %v", runError)
	}
}
