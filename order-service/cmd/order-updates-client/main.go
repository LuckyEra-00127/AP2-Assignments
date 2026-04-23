package main

import (
	"context"
	"io"
	"log"
	"os"
	"time"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/order-updates-client <ORDER_ID>")
	}

	addr := getEnv("ORDER_TRACKING_GRPC_ADDR", "localhost:50052")

	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("failed to connect to order tracking grpc server: %v", err)
	}
	defer conn.Close()

	client := pb.NewOrderTrackingServiceClient(conn)

	stream, err := client.SubscribeToOrderUpdates(
		context.Background(),
		&pb.OrderRequest{OrderId: os.Args[1]},
	)
	if err != nil {
		log.Fatalf("subscribe failed: %v", err)
	}

	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return
		}
		if err != nil {
			log.Fatalf("stream receive failed: %v", err)
		}

		log.Printf(
			"order=%s status=%s changed_at=%s",
			msg.GetOrderId(),
			msg.GetStatus(),
			msg.GetChangedAt().AsTime().Format(time.RFC3339),
		)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
