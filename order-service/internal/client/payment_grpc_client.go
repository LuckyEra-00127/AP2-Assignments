package client

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"order-service/internal/domain"
	"order-service/internal/usecase"
)

type grpcPaymentClient struct {
	client pb.PaymentServiceClient
}

func NewGRPCPaymentClient(addr string) usecase.PaymentClient {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("failed to connect to payment grpc server: %v", err)
	}

	return &grpcPaymentClient{
		client: pb.NewPaymentServiceClient(conn),
	}
}

func (c *grpcPaymentClient) AuthorizePayment(orderID string, amount int64) (*usecase.PaymentResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp, err := c.client.ProcessPayment(ctx, &pb.PaymentRequest{
		OrderId: orderID,
		Amount:  amount,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && (st.Code() == codes.Unavailable || st.Code() == codes.DeadlineExceeded) {
			return nil, domain.ErrPaymentServiceUnavailable
		}
		return nil, fmt.Errorf("grpc payment call failed: %w", err)
	}

	return &usecase.PaymentResponse{
		Status:        resp.GetStatus(),
		TransactionID: resp.GetTransactionId(),
	}, nil
}
