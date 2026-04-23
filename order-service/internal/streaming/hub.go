package streaming

import (
	"sync"

	pb "github.com/LuckyEra-00127/ap2-generated/gen/go/orderpayment/v1"
)

type Hub struct {
	mu   sync.RWMutex
	subs map[string]map[chan *pb.OrderStatusUpdate]struct{}
}

func NewHub() *Hub {
	return &Hub{
		subs: make(map[string]map[chan *pb.OrderStatusUpdate]struct{}),
	}
}

func (h *Hub) Subscribe(orderID string) chan *pb.OrderStatusUpdate {
	ch := make(chan *pb.OrderStatusUpdate, 8)

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.subs[orderID]; !ok {
		h.subs[orderID] = make(map[chan *pb.OrderStatusUpdate]struct{})
	}
	h.subs[orderID][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(orderID string, ch chan *pb.OrderStatusUpdate) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.subs[orderID]; ok {
		delete(h.subs[orderID], ch)
		if len(h.subs[orderID]) == 0 {
			delete(h.subs, orderID)
		}
	}
	close(ch)
}

func (h *Hub) Broadcast(update *pb.OrderStatusUpdate) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch := range h.subs[update.GetOrderId()] {
		select {
		case ch <- update:
		default:
		}
	}
}
