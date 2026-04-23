package main

import (
	"log"
	"order-service/internal/app"
	"os"

	_ "github.com/lib/pq" // PostgreSQL driver — must be imported in main
)

// main.go is the Composition Root. It reads config and starts the app.
// Manual Dependency Injection happens in app.New().
func main() {
	cfg := app.Config{
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPassword:        getEnv("DB_PASSWORD", "postgres"),
		DBName:            getEnv("DB_NAME", "order_db"),
		Port:              getEnv("PORT", "8080"),
		PaymentServiceURL: getEnv("PAYMENT_SERVICE_URL", "http://localhost:8081"),
	}

	a := app.New(cfg)
	if err := a.Run(); err != nil {
		log.Fatalf("order service failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
