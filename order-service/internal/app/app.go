package app

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	"order-service/internal/client"
	"order-service/internal/repository"
	"order-service/internal/streaming"
	transportGRPC "order-service/internal/transport/grpc"
	transportHTTP "order-service/internal/transport/http"
	"order-service/internal/usecase"
)

type Config struct {
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	HTTPPort        string
	OrderGRPCPort   string
	PaymentGRPCAddr string
}

type App struct {
	Config     Config
	Router     *gin.Engine
	DB         *sql.DB
	GRPCServer *grpc.Server
	Hub        *streaming.Hub
	dsn        string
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
		log.Fatalf("failed to ping database: %v", err)
	}

	repo := repository.NewPostgresOrderRepository(db)
	paymentClient := client.NewGRPCPaymentClient(cfg.PaymentGRPCAddr)
	uc := usecase.NewOrderUseCase(repo, paymentClient)

	httpHandler := transportHTTP.NewOrderHandler(uc)
	router := gin.Default()
	transportHTTP.RegisterRoutes(router, httpHandler)

	hub := streaming.NewHub()
	grpcServer := grpc.NewServer()
	pb.RegisterOrderTrackingServiceServer(
		grpcServer,
		transportGRPC.NewOrderTrackingServer(repo, hub),
	)

	return &App{
		Config:     cfg,
		Router:     router,
		DB:         db,
		GRPCServer: grpcServer,
		Hub:        hub,
		dsn:        dsn,
	}
}

func (a *App) Run() error {
	go func() {
		if err := streaming.StartDBNotifier(context.Background(), a.dsn, a.Hub); err != nil {
			log.Fatalf("order notifier failed: %v", err)
		}
	}()

	go func() {
		lis, err := net.Listen("tcp", ":"+a.Config.OrderGRPCPort)
		if err != nil {
			log.Fatalf("failed to listen for order grpc server: %v", err)
		}
		log.Printf("Order gRPC tracking server started on :%s", a.Config.OrderGRPCPort)
		if err := a.GRPCServer.Serve(lis); err != nil {
			log.Fatalf("order grpc server failed: %v", err)
		}
	}()

	log.Printf("Order HTTP server started on :%s", a.Config.HTTPPort)
	return a.Router.Run(":" + a.Config.HTTPPort)
}
