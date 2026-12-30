package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	"github.com/shanglihong/wasteland/backend/src/container"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fallback := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
		fallback.Error("failed to load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger := newAppLogger(cfg.App.Mode)
	slog.SetDefault(logger)

	if err := run(cfg, logger); err != nil {
		logger.Error("backend exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func newAppLogger(mode string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if strings.EqualFold(strings.TrimSpace(mode), gin.ReleaseMode) || !isTerminalFile(os.Stdout) {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(utils.NewPrettyLogHandler(os.Stdout, opts))
}

func isTerminalFile(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func run(cfg config.Config, logger *slog.Logger) error {
	gin.SetMode(strings.ToLower(strings.TrimSpace(cfg.App.Mode)))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	c, err := container.New(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := c.Close(); closeErr != nil {
			logger.Error("failed to close container resources", slog.String("error", closeErr.Error()))
		} else {
			logger.Info("infrastructure connections closed cleanly")
		}
	}()

	ln, err := net.Listen("tcp", cfg.App.Addr())
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.App.Addr(), err)
	}

	server := &http.Server{
		Addr:              cfg.App.Addr(),
		Handler:           c.HTTPHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if serveErr := server.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	logger.Info("backend server started",
		slog.String("addr", ln.Addr().String()),
		slog.String("mode", cfg.App.Mode),
	)

	select {
	case serveErr := <-errCh:
		return serveErr
	case <-ctx.Done():
		logger.Info("shutdown signal received, draining server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return err
	}
	logger.Info("http server stopped")
	return nil
}
