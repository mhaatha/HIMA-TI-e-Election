package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/config"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/database"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/repository"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func main() {
	// Config initialization
	cfg, err := config.NewConfig()
	if err != nil {
		slog.Error("error while loading config", "error", err)
		os.Exit(1)
	}

	// Log initialization
	config.LogInit(cfg, os.Stderr)

	// Validator init
	config.ValidatorInit()

	// DB Init
	dbPool, err := database.ConnectDB(cfg)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	// User Routes
	userRepository := repository.NewUserRepository()
	votingAccessRepository := repository.NewVotingAccessRepository()
	userService := service.NewUserService(userRepository, votingAccessRepository, cfg, dbPool, config.Validate)
	userController := controller.NewUserController(userService)

	// Auth Routes
	authRepository := repository.NewAuthRepository()
	authService := service.NewAuthService(authRepository, userService, dbPool, config.Validate)
	authController := controller.NewAuthController(authService)

	// Upload Routes
	uploadRepository := repository.NewUploadRepository()
	uploadService := service.NewUploadService(uploadRepository, cfg, dbPool, config.Validate)
	uploadController := controller.NewUploadController(uploadService)

	// Download Routes
	downloadRepository := repository.NewDownloadRepository()
	downloadService := service.NewDownloadService(downloadRepository, cfg, dbPool, config.Validate)
	downloadController := controller.NewDownloadController(downloadService)

	// Log Routes

	// Vote Routes
	voteRepository := repository.NewVoteRepository()
	voteService := service.NewVoteService(voteRepository, votingAccessRepository, authRepository, userService, dbPool, config.Validate)
	voteController := controller.NewVoteController(voteService, dbPool)

	// Candidate Routes
	candidateRepository := repository.NewCandidateRepository()
	candidateService := service.NewCandidateService(candidateRepository, cfg, voteService, dbPool, config.Validate)

	// Inject candidateService to voteService to solve Circular Dependency
	voteService.SetCandidateService(candidateService)

	// Candidate Controller
	candidateController := controller.NewCandidateController(candidateService)

	router := httprouter.New()

	// User Path
	router.POST("/api/users", middleware.AdminMiddleware(userController.Create, authService))
	router.GET("/api/users", middleware.AdminMiddleware(userController.GetAll, authService))
	// router.PATCH("/api/users/current", middleware.UserMiddleware(userController.UpdateCurrent, authService))
	router.GET("/api/users/current", middleware.UserMiddleware(userController.GetCurrent, authService))
	router.PATCH("/api/users/:userId", middleware.AdminMiddleware(userController.UpdateById, authService))
	router.DELETE("/api/users/:userId", middleware.AdminMiddleware(userController.DeleteById, authService))
	router.POST("/api/users/bulk", middleware.AdminMiddleware(userController.BulkCreate, authService))
	router.POST("/api/users/generate-passwords", middleware.AdminMiddleware(userController.GeneratePassword, authService))

	// Auth Path
	router.POST("/api/auth/login", authController.Login)
	router.POST("/api/auth/logout", middleware.UserMiddleware(authController.Logout, authService))

	// Upload Path
	router.GET("/api/upload/candidates/presigned-url", middleware.AdminMiddleware(uploadController.GetPresignedUrl, authService))

	// Download Path
	router.GET("/api/download/logs/vote", middleware.AdminMiddleware(downloadController.GetPresignedUrl, authService))

	// Candidate Path
	router.POST("/api/candidates", middleware.AdminMiddleware(candidateController.Create, authService))
	router.GET("/api/candidates", middleware.UserMiddleware(candidateController.GetCandidates, authService))
	router.GET("/api/candidates/:candidateId", middleware.AdminMiddleware(candidateController.GetCandidateById, authService))
	router.PATCH("/api/candidates/:candidateId", middleware.AdminMiddleware(candidateController.UpdateCandidateById, authService))
	router.DELETE("/api/candidates/:candidateId", middleware.AdminMiddleware(candidateController.DeleteCandidateById, authService))

	// Vote Path
	router.POST("/api/votes", middleware.UserMiddleware(voteController.Save, authService))
	router.GET("/api/votes/:candidateId", middleware.AdminMiddleware(voteController.GetTotalVotesByCandidateId, authService))
	router.GET("/ws/votes", middleware.AdminMiddleware(voteController.VotesLiveResult, authService))
	router.GET("/api/user/vote-status", middleware.UserMiddleware(voteController.CheckIfUserHasVoted, authService))

	go voteController.ListenToDB(context.Background())

	server := http.Server{
		Addr:    ":" + strconv.Itoa(cfg.ServerPort),
		Handler: middleware.CORSMiddleware(middleware.LoggingMiddleware(router)),
	}

	// Server goroutine
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("starting server on :" + strconv.Itoa(cfg.ServerPort))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Block until it receives SIGINT or SIGTERM
	select {
	case err := <-serverErr:
		slog.Error("HTTP server error", "err", err)
		os.Exit(1)
	case <-ctx.Done():
		slog.Info("signal received, begin graceful shutdown")
	}

	// Shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("incomplete shutdown", "err", err)
		server.Close()
	}

	// Close services connection
	dbPool.Close()
	slog.Info("graceful shutdown success")
}
