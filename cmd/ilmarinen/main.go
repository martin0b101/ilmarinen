package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/martin0b101/ilmarinen/config"
	httpServer "github.com/martin0b101/ilmarinen/internal/api"
	"github.com/martin0b101/ilmarinen/internal/domain/job"
	"github.com/martin0b101/ilmarinen/internal/execution/executor"
	"github.com/martin0b101/ilmarinen/internal/execution/orchestrator"
	"github.com/martin0b101/ilmarinen/internal/execution/queue"
	"github.com/martin0b101/ilmarinen/internal/operations/email"
	"github.com/martin0b101/ilmarinen/internal/postgres"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	db, err := postgres.NewDB(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	jobRepository := postgres.NewJobRepository(db)
	queueService := queue.NewQueueService(jobRepository, &cfg.Job)
	registry := executor.NewRegistry()

	emailSender := email.NewSmtpSender()
	emailExecutor := executor.NewEmailExecutor(emailSender)
	registry.Register(job.EmailJobType, emailExecutor)

	app := orchestrator.NewOrchestrator(
		cfg.Worker.Counter,
		queueService,
		registry,
	)

	server := httpServer.NewServer(
		cfg.Address,
		cfg.Port,
		queueService,
	)

	errCh := make(chan error, 2)

	// Start HTTP server.
	go func() {
		if err := server.Start(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// Start worker orchestrator.
	go func() {
		if err := app.Run(ctx); err != nil {
			errCh <- err
		}
	}()

	var runErr error

	select {
	case err := <-errCh:
		runErr = err
		stop()
	case <-ctx.Done():
	}

	// Gracefully shut down HTTP server.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		if runErr == nil {
			runErr = err
		} else {
			runErr = errors.Join(runErr, err)
		}
	}

	return runErr
}
