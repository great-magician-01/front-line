package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/great-magician-01/front-line/internal/auth"
	"github.com/great-magician-01/front-line/internal/config"
	"github.com/great-magician-01/front-line/internal/httpapi"
	"github.com/great-magician-01/front-line/internal/logging"
	"github.com/great-magician-01/front-line/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "front-line:", err)
		os.Exit(1)
	}
	logger, closeLogs, err := logging.New(cfg.LogLevel, cfg.LogDir, cfg.Location)
	if err != nil {
		fmt.Fprintln(os.Stderr, "front-line:", err)
		os.Exit(1)
	}
	defer closeLogs()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg, logger); err != nil {
		logger.Error("front-line stopped with error", "error", err.Error())
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	startupCtx, cancelStartup := context.WithTimeout(ctx, 30*time.Second)
	defer cancelStartup()

	st, err := store.Open(startupCtx, cfg.DSN(), cfg.DB.Schema)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(startupCtx); err != nil {
		return err
	}
	adminPasswordHash, adminCreated, err := initializeAdmin(startupCtx, st, os.Stdout)
	if err != nil {
		return err
	}

	handler := httpapi.New(httpapi.Deps{
		Store:             st,
		Logger:            logger,
		Location:          cfg.Location,
		Timezone:          cfg.Timezone,
		SessionTTL:        cfg.SessionTTL,
		CookieSecure:      cfg.CookieSecure,
		InternalToken:     cfg.InternalToken,
		AdminPasswordHash: adminPasswordHash,
		PublicBaseURL:     cfg.PublicBaseURL,
		TrustedProxyCIDRs: cfg.TrustedProxyCIDRs,
	}).Handler()
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       120 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sessionJanitor(runCtx, st, logger)
	}()

	errCh := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()
	logger.Info("front-line started",
		"addr", server.Addr,
		"timezone", cfg.Timezone,
		"db_schema", cfg.DB.Schema,
		"cookie_secure", cfg.CookieSecure,
		"admin_username", store.AdminUsername,
		"admin_created", adminCreated,
	)

	var runErr error
	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	case err := <-errCh:
		runErr = err
		if err != nil {
			logger.Error("http server stopped unexpectedly", "error", err.Error())
		}
	}
	cancelRun()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	_ = server.Shutdown(shutdownCtx)
	cancelShutdown()
	wg.Wait()
	return runErr
}

func initializeAdmin(ctx context.Context, st *store.Store, output io.Writer) (string, bool, error) {
	admin, err := st.GetUserByUsername(ctx, store.AdminUsername)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return "", false, fmt.Errorf("load admin user: %w", err)
	}
	adminCreated := false
	if errors.Is(err, store.ErrNotFound) {
		initialAdminPassword, generateErr := auth.GeneratePassword()
		if generateErr != nil {
			return "", false, generateErr
		}
		passwordHash, hashErr := auth.HashPassword(initialAdminPassword)
		if hashErr != nil {
			return "", false, fmt.Errorf("hash initial admin password: %w", hashErr)
		}
		outputAttempted := false
		adminCreated, err = st.EnsureAdminAndNotify(ctx, passwordHash, func() error {
			// Deliberately bypass the structured logger so app.log never contains the password.
			outputAttempted = true
			if _, writeErr := fmt.Fprintf(output, "\nfront-line initial admin credentials (shown only once):\nusername: %s\npassword: %s\n\n", store.AdminUsername, initialAdminPassword); writeErr != nil {
				return fmt.Errorf("write initial admin credentials: %w", writeErr)
			}
			return nil
		})
		if err != nil {
			if outputAttempted {
				fmt.Fprintln(output, "\nfront-line admin initialization failed; discard the credentials above.")
			}
			return "", false, err
		}
		admin, err = st.GetUserByUsername(ctx, store.AdminUsername)
		if err != nil {
			return "", false, fmt.Errorf("reload admin user: %w", err)
		}
	}
	return admin.PasswordHash, adminCreated, nil
}

func sessionJanitor(ctx context.Context, st *store.Store, logger *slog.Logger) {
	cleanup := func() {
		cleanupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		n, err := st.DeleteExpiredSessions(cleanupCtx)
		if err != nil {
			if ctx.Err() == nil {
				logger.Warn("session cleanup failed", "error", err.Error())
			}
			return
		}
		if n > 0 {
			logger.Info("expired sessions removed", "count", n)
		}
	}
	cleanup()
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanup()
		}
	}
}
