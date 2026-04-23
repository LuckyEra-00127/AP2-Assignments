package app

import (
	"database/sql"
	"fmt"
	"log"
	"order-service/internal/client"
	"order-service/internal/repository"
	transportHTTP "order-service/internal/transport/http"
	"order-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

// Config holds all configuration for the Order Service.
type Config struct {
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	Port              string
	PaymentServiceURL string
}

// App holds the wired-up application.
type App struct {
	Config Config
	Router *gin.Engine
	DB     *sql.DB
}

// New builds the application: connects to DB, wires dependencies (Composition Root logic).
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
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("Connected to Order database")

	// Dependency Injection (manual, as required by Clean Architecture)
	repo := repository.NewPostgresOrderRepository(db)
	paymentClient := client.NewHTTPPaymentClient(cfg.PaymentServiceURL)
	uc := usecase.NewOrderUseCase(repo, paymentClient)
	handler := transportHTTP.NewOrderHandler(uc)

	router := gin.Default()
	transportHTTP.RegisterRoutes(router, handler)

	return &App{Config: cfg, Router: router, DB: db}
}

func (a *App) Run() error {
	log.Printf("Order Service starting on port %s", a.Config.Port)
	return a.Router.Run(":" + a.Config.Port)
}
