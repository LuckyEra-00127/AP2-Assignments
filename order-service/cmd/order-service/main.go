package main

import (
	"log"
	"order-service/internal/app"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	cfg := app.Config{
		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          getEnv("DB_PORT", "5432"),
		DBUser:          getEnv("DB_USER", "postgres"),
		DBPassword:      getEnv("DB_PASSWORD", "postgres"),
		DBName:          getEnv("DB_NAME", "order_db"),
		HTTPPort:        getEnv("PORT", "8080"),
		OrderGRPCPort:   getEnv("ORDER_GRPC_PORT", "50052"),
		PaymentGRPCAddr: getEnv("PAYMENT_GRPC_ADDR", "localhost:50051"),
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
