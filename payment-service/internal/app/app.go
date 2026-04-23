package app

import (
	"database/sql"
	"fmt"
	"log"
	"net"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
	"google.golang.org/grpc"

	"payment-service/internal/repository"
	transportGRPC "payment-service/internal/transport/grpc"
	"payment-service/internal/usecase"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	GRPCPort   string
}

type App struct {
	Config     Config
	DB         *sql.DB
	GRPCServer *grpc.Server
}

func New(cfg Config) *App {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open payment database connection: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping payment database: %v", err)
	}

	repo := repository.NewPostgresPaymentRepository(db)
	uc := usecase.NewPaymentUseCase(repo)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(transportGRPC.LoggingInterceptor),
	)
	pb.RegisterPaymentServiceServer(
		grpcServer,
		transportGRPC.NewPaymentGRPCServer(uc),
	)

	return &App{
		Config:     cfg,
		DB:         db,
		GRPCServer: grpcServer,
	}
}

func (a *App) Run() error {
	lis, err := net.Listen("tcp", ":"+a.Config.GRPCPort)
	if err != nil {
		return err
	}

	log.Printf("Payment gRPC server started on :%s", a.Config.GRPCPort)
	return a.GRPCServer.Serve(lis)
}
