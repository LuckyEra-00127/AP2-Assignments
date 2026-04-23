package grpc

import (
	"context"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"payment-service/internal/usecase"
)

type PaymentGRPCServer struct {
	pb.UnimplementedPaymentServiceServer
	uc usecase.PaymentUseCase
}

func NewPaymentGRPCServer(uc usecase.PaymentUseCase) *PaymentGRPCServer {
	return &PaymentGRPCServer{uc: uc}
}

func (s *PaymentGRPCServer) ProcessPayment(
	ctx context.Context,
	req *pb.PaymentRequest,
) (*pb.PaymentResponse, error) {
	if req.GetOrderId() == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}
	if req.GetAmount() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be greater than 0")
	}

	payment, err := s.uc.Authorize(req.GetOrderId(), req.GetAmount())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to authorize payment: %v", err)
	}

	return &pb.PaymentResponse{
		PaymentId:     payment.ID,
		TransactionId: payment.TransactionID,
		Status:        payment.Status,
		CreatedAt:     timestamppb.New(payment.CreatedAt),
	}, nil
}
