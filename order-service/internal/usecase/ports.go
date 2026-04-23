package usecase

// PaymentResponse is the data the Order use case needs from the Payment service.
// Defined here (use case layer) to keep the domain ignorant of HTTP details.
type PaymentResponse struct {
	Status        string `json:"status"`
	TransactionID string `json:"transaction_id"`
}

// PaymentClient is the Port (interface) that the use case depends on.
// The HTTP adapter in the client package implements this interface.
type PaymentClient interface {
	AuthorizePayment(orderID string, amount int64) (*PaymentResponse, error)
}
