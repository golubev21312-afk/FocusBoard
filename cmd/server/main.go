package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "focusboard/docs"
	"focusboard/config"
	"focusboard/internal/handler"
	"focusboard/internal/middleware"
	"focusboard/internal/repository"
	"focusboard/internal/service"
	"focusboard/pkg/migrate"
	"focusboard/pkg/postgres"
)

// @title           FocusBoard API
// @version         1.0
// @description     API для управления задачами с тайм-трекингом и аналитикой продуктивности.

// @host      localhost:8080
// @BasePath  /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading environment variables")
	}

	cfg := config.Load()

	if err := migrate.Run(cfg.DatabaseURL, "./migrations"); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("Migrations applied successfully")

	pool, err := postgres.NewPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("Connected to PostgreSQL")

	// ── repositories ──────────────────────────────────────────────────────
	userRepo := repository.NewUserRepository(pool)
	tokenRepo := repository.NewRefreshTokenRepository(pool)
	projectRepo := repository.NewProjectRepository(pool)
	taskRepo := repository.NewTaskRepository(pool)
	timeLogRepo := repository.NewTimeLogRepository(pool)

	// ── services ──────────────────────────────────────────────────────────
	authSvc := service.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret, cfg.JWTAccessTTLMinutes, cfg.JWTRefreshTTLDays)
	projectSvc := service.NewProjectService(projectRepo)
	taskSvc := service.NewTaskService(taskRepo, projectRepo)
	timeTrackingSvc := service.NewTimeTrackingService(timeLogRepo, taskSvc)

	// ── handlers ──────────────────────────────────────────────────────────
	authHandler := handler.NewAuthHandler(authSvc)
	projectHandler := handler.NewProjectHandler(projectSvc)
	taskHandler := handler.NewTaskHandler(taskSvc)
	timeTrackingHandler := handler.NewTimeTrackingHandler(timeTrackingSvc)
	analyticsHandler := handler.NewAnalyticsHandler(cfg.AnalyticsServiceURL)

	// ── router ────────────────────────────────────────────────────────────
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	router.GET("/", handler.IndexHandler)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.Refresh)
	auth.POST("/logout", authHandler.Logout)

	// Protected routes
	protected := api.Group("/", middleware.AuthMiddleware(authSvc))

	// Projects
	projects := protected.Group("/projects")
	projects.GET("", projectHandler.GetAll)
	projects.POST("", projectHandler.Create)
	projects.PUT("/:id", projectHandler.Update)
	projects.DELETE("/:id", projectHandler.Delete)

	// Tasks
	tasks := protected.Group("/tasks")
	tasks.GET("", taskHandler.GetAll)
	tasks.POST("", taskHandler.Create)
	tasks.PUT("/:id", taskHandler.Update)
	tasks.DELETE("/:id", taskHandler.Delete)

	// Time tracking
	tasks.POST("/:id/start", timeTrackingHandler.Start)
	tasks.POST("/:id/stop", timeTrackingHandler.Stop)
	tasks.GET("/:id/logs", timeTrackingHandler.GetLogs)

	// Analytics proxy
	analytics := protected.Group("/analytics")
	analytics.GET("/overview", analyticsHandler.Overview)
	analytics.GET("/productivity", analyticsHandler.Productivity)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		log.Printf("Server started on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
