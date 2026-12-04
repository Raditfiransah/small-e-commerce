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

var (
	ErrProductNotFound = errors.New("product not found")
	ErrVariantRequired = errors.New("variant is required")
	ErrVariantNotFound = errors.New("variant not found")
)

type Inventory struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewInventory(baseURL, token string) *Inventory {
	return &Inventory{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Inventory) Price(ctx context.Context, productID, variantID string) (float64, error) {
	query := url.Values{}
	query.Set("product_id", productID)
	if variantID != "" {
		query.Set("variant_id", variantID)
	}
	endpoint := c.baseURL + "/internal/items/price?" + query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set(middleware.InternalTokenHeader, c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusBadRequest:
		return 0, ErrVariantRequired
	case http.StatusNotFound:
		return 0, ErrProductNotFound
	case http.StatusOK:
	default:
		return 0, fmt.Errorf("inventory returned %s", resp.Status)
	}

	var item struct {
		Price float64 `json:"price"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return 0, err
	}

	return item.Price, nil
}
