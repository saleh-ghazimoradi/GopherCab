package cmd

import (
	"errors"
	"fmt"
	"github.com/saleh-ghazimoradi/GopherCab/api-gateway/config"
	"github.com/saleh-ghazimoradi/GopherCab/api-gateway/internal/server"
	"log/slog"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

// httpCmd represents the http command
var httpCmd = &cobra.Command{
	Use:   "http",
	Short: "A brief description of your command",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("http called")

		/*----------Logger----------*/
		logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if len(groups) == 0 && a.Key == slog.TimeKey {
					t := a.Value.Time()
					a.Value = slog.StringValue(t.Format("2006-01-02T15:04:05"))
				}
				return a
			},
		}))

		/*----------Config----------*/
		cfg, err := config.GetConfigInstance()
		if err != nil {
			logger.Error("failed to get config", "error", err)
			return
		}

		/*----------HTTP Server----------*/
		httpServer := server.NewHTTPServer(
			server.WithHost(cfg.Server.Host),
			server.WithPort(cfg.Server.Port),
			server.WithHandler(nil),
			server.WithWriteTimeout(cfg.Server.WriteTimeout),
			server.WithReadTimeout(cfg.Server.ReadTimeout),
			server.WithIdleTimeout(cfg.Server.IdleTimeout),
			server.WithErrLog(slog.NewLogLogger(logger.Handler(), slog.LevelDebug)),
			server.WithLogger(logger),
		)

		logger.Info("starting server", "addr", cfg.Server.Host+":"+cfg.Server.Port, "env", cfg.Application.Environment)
		if err := httpServer.Connect(); err != nil && errors.Is(err, http.ErrServerClosed) {
			logger.Error("failed to start http server", "error", err)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(httpCmd)
}
