package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Raditfiransah/orderflow/contracts/middleware"
)

var ErrOrderNotFound = errors.New("order not found")

type OrderContext struct {
	OrderID    string  `json:"order_id"`
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
	Status     string  `json:"status"`
}

type OrderClient struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewOrderClient(baseURL, token string) *OrderClient {
	return &OrderClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *OrderClient) PaymentContext(ctx context.Context, orderID string) (OrderContext, error) {
	endpoint := c.baseURL + "/internal/orders/" + url.PathEscape(orderID) + "/payment-context"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return OrderContext{}, err
	}
	req.Header.Set(middleware.InternalTokenHeader, c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return OrderContext{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return OrderContext{}, ErrOrderNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return OrderContext{}, fmt.Errorf("order service returned %s", resp.Status)
	}

	var result OrderContext
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return OrderContext{}, err
	}
	return result, nil
}
