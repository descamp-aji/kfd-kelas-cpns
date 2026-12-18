package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kelas-cpns/api/internal/config"
	"github.com/kelas-cpns/api/internal/database"
	"github.com/kelas-cpns/api/internal/handler"
	"github.com/kelas-cpns/api/internal/payment"
	"github.com/kelas-cpns/api/internal/repository"
	"github.com/kelas-cpns/api/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx := context.Background()
	db, err := database.NewMySQL(ctx, cfg)
	if err != nil {
		logger.Error("failed to connect mysql", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	txManager := database.NewTxManager(db)

	// Repositories
	userRepo := repository.NewUserRepo(db)
	courseRepo := repository.NewCourseRepo(db)
	enrollmentRepo := repository.NewEnrollmentRepo(db)
	paymentRepo := repository.NewPaymentRepo(db)
	liveSessionRepo := repository.NewLiveSessionRepo(db)
	examRepo := repository.NewExamRepo(db)

	// Payment gateway adapter (MVP manual transfer + HMAC webhook verifier)
	gateway := payment.NewManualTransferGateway(cfg.PaymentWebhookSecret)

	// Services
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
	courseSvc := service.NewCourseService(courseRepo)
	learningSvc := service.NewLearningService(courseRepo, enrollmentRepo)
	paymentSvc := service.NewPaymentService(txManager, courseRepo, enrollmentRepo, paymentRepo, gateway)
	liveSessionSvc := service.NewLiveSessionService(courseRepo, enrollmentRepo, liveSessionRepo)
	examSvc := service.NewExamService(txManager, courseRepo, enrollmentRepo, examRepo)

	// HTTP Router
	router := handler.NewRouter(handler.RouterDeps{
		Logger:             logger,
		JWTSecret:          cfg.JWTSecret,
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
		AuthHandler:        handler.NewAuthHandler(authSvc),
		CourseHandler:      handler.NewCourseHandler(courseSvc),
		LearningHandler:    handler.NewLearningHandler(learningSvc),
		PaymentHandler:     handler.NewPaymentHandler(paymentSvc),
		LiveSessionHandler: handler.NewLiveSessionHandler(liveSessionSvc),
		ExamHandler:        handler.NewExamHandler(examSvc),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("starting kelas cpns api server", slog.String("addr", srv.Addr), slog.String("env", cfg.AppEnv))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.String("error", err.Error()))
	}
}
