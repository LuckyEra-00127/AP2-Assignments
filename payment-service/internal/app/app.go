package app

import (
	"database/sql"
	"fmt"
	"log"
	"payment-service/internal/repository"
	transportHTTP "payment-service/internal/transport/http"
	"payment-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	Port       string
}

type App struct {
	Config Config
	Router *gin.Engine
	DB     *sql.DB
}

func New(cfg Config) *App {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database connection: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping payment database: %v", err)
	}
	log.Println("Connected to Payment database")

	// Manual Dependency Injection (Composition Root)
	repo := repository.NewPostgresPaymentRepository(db)
	uc := usecase.NewPaymentUseCase(repo)
	handler := transportHTTP.NewPaymentHandler(uc)

	router := gin.Default()
	transportHTTP.RegisterRoutes(router, handler)

	return &App{Config: cfg, Router: router, DB: db}
}

func (a *App) Run() error {
	log.Printf("Payment Service starting on port %s", a.Config.Port)
	return a.Router.Run(":" + a.Config.Port)
}
