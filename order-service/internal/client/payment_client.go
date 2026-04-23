package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"order-service/internal/domain"
	"order-service/internal/usecase"
	"time"
)

type httpPaymentClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPPaymentClient creates the client with a mandatory 2-second timeout.
func NewHTTPPaymentClient(baseURL string) usecase.PaymentClient {
	return &httpPaymentClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 2 * time.Second,
		},
	}
}

type authorizeRequest struct {
	OrderID string `json:"order_id"`
	Amount  int64  `json:"amount"`
}

func (c *httpPaymentClient) AuthorizePayment(orderID string, amount int64) (*usecase.PaymentResponse, error) {
	body, err := json.Marshal(authorizeRequest{OrderID: orderID, Amount: amount})
	if err != nil {
		return nil, fmt.Errorf("marshal failed: %w", err)
	}

	resp, err := c.httpClient.Post(
		fmt.Sprintf("%s/payments", c.baseURL),
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		// Covers: connection refused, DNS failure, timeout exceeded
		return nil, domain.ErrPaymentServiceUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return nil, domain.ErrPaymentServiceUnavailable
	}

	var result usecase.PaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}

	return &result, nil
}
