package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type HTTPServer struct {
	host         string
	port         string
	handler      http.Handler
	writeTimeout time.Duration
	readTimeout  time.Duration
	idleTimeout  time.Duration
	errLog       *log.Logger
	logger       *slog.Logger
}

type Option func(*HTTPServer)

func WithHost(host string) Option {
	return func(h *HTTPServer) {
		h.host = host
	}
}

func WithPort(port string) Option {
	return func(h *HTTPServer) {
		h.port = port
	}
}

func WithHandler(handler http.Handler) Option {
	return func(h *HTTPServer) {
		h.handler = handler
	}
}

func WithWriteTimeout(writeTimeout time.Duration) Option {
	return func(h *HTTPServer) {
		h.writeTimeout = writeTimeout
	}
}

func WithReadTimeout(readTimeout time.Duration) Option {
	return func(h *HTTPServer) {
		h.readTimeout = readTimeout
	}
}

func WithIdleTimeout(idleTimeout time.Duration) Option {
	return func(h *HTTPServer) {
		h.idleTimeout = idleTimeout
	}
}

func WithErrLog(errLog *log.Logger) Option {
	return func(h *HTTPServer) {
		h.errLog = errLog
	}
}

func WithLogger(logger *slog.Logger) Option {
	return func(h *HTTPServer) {
		h.logger = logger
	}
}

func (h *HTTPServer) addr() string {
	return fmt.Sprintf("%s:%s", h.host, h.port)
}

func (h *HTTPServer) Connect() error {
	server := &http.Server{
		Addr:         h.addr(),
		Handler:      h.handler,
		IdleTimeout:  h.idleTimeout,
		ReadTimeout:  h.readTimeout,
		WriteTimeout: h.writeTimeout,
		ErrorLog:     h.errLog,
	}

	shutdownError := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		se := <-quit

		h.logger.Info("caught shutdown signal", "signal", se.String())

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			h.logger.Error("shutdown error", "error", err)
			shutdownError <- err
		} else {
			h.logger.Info("completing background tasks", "addr", server.Addr)
			shutdownError <- nil
		}
	}()

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen error: %w", err)
	}

	if err := <-shutdownError; err != nil {
		return fmt.Errorf("shutdown failed: %w", err)
	}

	h.logger.Info("Stopped server", "addr", server.Addr)
	return nil
}

func NewHTTPServer(opt ...Option) *HTTPServer {
	srv := &HTTPServer{}
	for _, o := range opt {
		o(srv)
	}
	return srv
}
