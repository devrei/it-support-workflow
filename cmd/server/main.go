package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/devrei/it-support-workflow/internal/httpapp"
	"github.com/devrei/it-support-workflow/internal/intake"
	"github.com/devrei/it-support-workflow/internal/knowledge"
	"github.com/devrei/it-support-workflow/internal/support"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databasePath := os.Getenv("SQLITE_PATH")
	if databasePath == "" {
		databasePath = filepath.Join("data", "demo.db")
	}
	intakeStore, err := intake.Open(databasePath, time.Now)
	if err != nil {
		slog.Error("open temporary intake database", "error", err)
		os.Exit(1)
	}
	defer intakeStore.Close()

	store := support.NewStore(time.Now)
	knowledgeIndex, err := knowledge.NewIndex()
	if err != nil {
		slog.Error("load support knowledge", "error", err)
		os.Exit(1)
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           httpapp.New(store, intakeStore, knowledgeIndex),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownSignals, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-shutdownSignals.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("graceful shutdown failed", "error", err)
		}
	}()

	slog.Info("IT support workflow listening", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server stopped unexpectedly", "error", err)
		os.Exit(1)
	}
}
