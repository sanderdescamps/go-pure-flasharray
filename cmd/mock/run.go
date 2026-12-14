package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/mock"
	"github.com/spf13/cobra"
)

func NewRunCommand() *cobra.Command {
	var (
		username    string
		apiToken    string
		dataDir     string
		address     string
		port        int
		disableAuth bool
	)

	runCmd := &cobra.Command{
		Use:   "run",
		Short: "Start the mock API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := slog.New(NewCobraLogHandler(cmd.OutOrStdout(), getLogLevel()))
			logger.Info("Set logger", "level", getLogLevel())

			options := []mock.MockOption{
				mock.WithUsername(username),
				mock.WithAPIToken(apiToken),
				mock.WithAddr(address, port),
			}
			if disableAuth {
				options = append(options, mock.WithDisableAuth())
			}

			var m *mock.Mock
			if dataDir != "" {
				var err error
				m, err = mock.NewMockFromExport(dataDir, logger, options...)
				if err != nil {
					return fmt.Errorf("failed to load dataDir: %w", err)
				}
			} else {
				m = mock.NewMock(logger, options...)
			}

			quit := make(chan os.Signal, 1)
			signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

			serverErr := make(chan error, 1)
			go func() {
				serverErr <- m.ListenAndServe()
			}()

			select {
			case sig := <-quit:
				logger.InfoContext(cmd.Context(), "Received signal", "signal", sig)
				if err := m.Shutdown(cmd.Context()); err != nil {
					return fmt.Errorf("shutdown error: %w", err)
				}
				logger.InfoContext(cmd.Context(), "Server shutdown successfully")
				return nil
			case err := <-serverErr:
				if err != nil && !errors.Is(err, http.ErrServerClosed) {
					return err
				}
				return nil
			}
		},
	}

	runCmd.Flags().StringVarP(&username, "username", "u", "pureuser", "Username for API authentication")
	runCmd.Flags().StringVarP(&apiToken, "api-token", "t", "fake-auth-token", "API token for authentication")
	runCmd.Flags().StringVarP(&dataDir, "data-dir", "d", "", "Directory path to load test data from")
	runCmd.Flags().StringVarP(&address, "address", "a", "127.0.0.1", "Server listen address")
	runCmd.Flags().IntVarP(&port, "port", "p", 8080, "Server listen port")
	runCmd.Flags().BoolVarP(&disableAuth, "disable-auth", "s", false, "Disable authentication")
	return runCmd
}
