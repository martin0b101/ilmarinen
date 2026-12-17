package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/martin0b101/ilmarinen/config"
	ilmarinenv1 "github.com/martin0b101/ilmarinen/gen/ilmarinen/v1"
	grpcserver "github.com/martin0b101/ilmarinen/internal/grpc"
	"github.com/martin0b101/ilmarinen/internal/execution"
	"github.com/martin0b101/ilmarinen/internal/execution/native"
	"github.com/martin0b101/ilmarinen/internal/job"
	"github.com/martin0b101/ilmarinen/internal/operations"
	"github.com/martin0b101/ilmarinen/internal/operations/builtin/email"
	"github.com/martin0b101/ilmarinen/internal/operations/builtin/email/provider/smtp"
	"github.com/martin0b101/ilmarinen/internal/operations/builtin/report"
	"github.com/martin0b101/ilmarinen/internal/operations/builtin/report/excel"
	"github.com/martin0b101/ilmarinen/internal/operations/builtin/report/pdf"
	"github.com/martin0b101/ilmarinen/internal/postgres"
	"github.com/martin0b101/ilmarinen/internal/worker"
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

	grpcServer := grpcserver.NewServer(fmt.Sprintf(":%d", cfg.Port))

	jobRepository := postgres.NewJobRepository(db)
	jobService := job.NewJobService(jobRepository)

	
	smtpSender := smtp.NewSmtpSender()
	emailSender := email.NewEmailSender(smtpSender)

	pdfGenerator := pdf.NewPdfGenerator()
	excelGenerator := excel.NewExcelGenerator()

	reportGenerator, err := report.NewReportGenerator(pdfGenerator, excelGenerator)
	if err != nil {
		log.Fatal(err)
	}
	
	registry := operations.NewRegistry()
	registry.Register(emailSender)
	registry.Register(reportGenerator)

	nativeExecutor := native.NewNativeExecutor(registry)

	executorEngine, err := execution.NewEngine(nativeExecutor)

	jobHandler := grpcserver.NewJobHandler(jobService, &cfg.Job)

	ilmarinenv1.RegisterJobServiceServer(
		grpcServer.Server(),
		jobHandler,	
	)

	go func() {
		fmt.Println("Starting GRPC server...")
		if err := grpcServer.Start(); err != nil {
			log.Printf("gRPC server stopped: %v", err)
		}
	}()

	workerPool := worker.NewWokerPool(cfg.Worker, jobService, executorEngine)
	fmt.Println("Starting worker pool...")
	err = workerPool.Start(ctx)
	if err != nil {
    	return err
	}

	return nil
}
