package streaming

import (
	"context"
	"encoding/json"
	"log"
	"time"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
	"github.com/lib/pq"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type orderStatusEvent struct {
	OrderID   string    `json:"order_id"`
	Status    string    `json:"status"`
	ChangedAt time.Time `json:"changed_at"`
}

func StartDBNotifier(ctx context.Context, dsn string, hub *Hub) error {
	listener := pq.NewListener(dsn, 10*time.Second, time.Minute, nil)
	if err := listener.Listen("order_status_updates"); err != nil {
		return err
	}
	defer listener.Close()

	for {
		select {
		case <-ctx.Done():
			return nil
		case n := <-listener.Notify:
			if n == nil {
				continue
			}

			var ev orderStatusEvent
			if err := json.Unmarshal([]byte(n.Extra), &ev); err != nil {
				log.Printf("invalid notify payload: %v", err)
				continue
			}

			hub.Broadcast(&pb.OrderStatusUpdate{
				OrderId:   ev.OrderID,
				Status:    ev.Status,
				ChangedAt: timestamppb.New(ev.ChangedAt),
			})
		}
	}
}
