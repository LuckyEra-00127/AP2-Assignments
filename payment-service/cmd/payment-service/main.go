package main

import (
	"log"
	"os"
	"payment-service/internal/app"

	_ "github.com/lib/pq"
)

func main() {
	cfg := app.Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "payment_db"),
		GRPCPort:   getEnv("PAYMENT_GRPC_PORT", "50051"),
	}

	a := app.New(cfg)
	if err := a.Run(); err != nil {
		log.Fatalf("payment service failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
