package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Raditfiransah/orderflow/contracts/middleware"
)

func TestInventoryPriceUsesInternalEndpoint(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/items/price" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("product_id"); got != "product-1" {
			t.Errorf("product_id = %q", got)
		}
		if got := r.URL.Query().Get("variant_id"); got != "" {
			t.Errorf("variant_id = %q", got)
		}
		if got := r.Header.Get(middleware.InternalTokenHeader); got != token {
			t.Errorf("token = %q, want %q", got, token)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"price": 12.5}`)
	}))
	defer server.Close()

	price, err := NewInventory(server.URL, token).Price(context.Background(), "product-1", "")
	if err != nil {
		t.Fatalf("Price() error = %v", err)
	}
	if price != 12.5 {
		t.Fatalf("price = %v, want 12.5", price)
	}
}

func TestInventoryPriceNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer server.Close()

	_, err := NewInventory(server.URL, "0123456789abcdef0123456789abcdef").Price(context.Background(), "missing", "")
	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("error = %v, want ErrProductNotFound", err)
	}
}
