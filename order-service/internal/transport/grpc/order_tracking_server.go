package grpc

import (
	"order-service/internal/domain"
	"order-service/internal/repository"
	"order-service/internal/streaming"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderTrackingServer struct {
	pb.UnimplementedOrderTrackingServiceServer
	repo repository.OrderRepository
	hub  *streaming.Hub
}

func NewOrderTrackingServer(repo repository.OrderRepository, hub *streaming.Hub) *OrderTrackingServer {
	return &OrderTrackingServer{
		repo: repo,
		hub:  hub,
	}
}

func (s *OrderTrackingServer) SubscribeToOrderUpdates(
	req *pb.OrderRequest,
	stream pb.OrderTrackingService_SubscribeToOrderUpdatesServer,
) error {
	if req.GetOrderId() == "" {
		return status.Error(codes.InvalidArgument, "order_id is required")
	}

	order, err := s.repo.FindByID(req.GetOrderId())
	if err != nil {
		if err == domain.ErrOrderNotFound {
			return status.Error(codes.NotFound, "order not found")
		}
		return status.Errorf(codes.Internal, "failed to load order: %v", err)
	}

	// send current snapshot first
	if err := stream.Send(&pb.OrderStatusUpdate{
		OrderId:   order.ID,
		Status:    order.Status,
		ChangedAt: timestamppb.New(order.CreatedAt),
	}); err != nil {
		return status.Errorf(codes.Unavailable, "failed to send initial snapshot: %v", err)
	}

	ch := s.hub.Subscribe(req.GetOrderId())
	defer s.hub.Unsubscribe(req.GetOrderId(), ch)

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case update := <-ch:
			if err := stream.Send(update); err != nil {
				return status.Errorf(codes.Unavailable, "failed to send update: %v", err)
			}
		}
	}
}
