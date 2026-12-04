package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Raditfiransah/orderflow/auth-service/internal/model"
	"github.com/Raditfiransah/orderflow/contracts/middleware"
)

func TestUserClientSendsInternalToken(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get(middleware.InternalTokenHeader); got != token {
			t.Errorf("token = %q, want %q", got, token)
		}
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/internal/users":
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			_, _ = io.WriteString(w, `{"id":"user-1","email":"user@example.com","role":"CUSTOMER"}`)
		case "/internal/users/by-email/user@example.com":
			if r.Method != http.MethodGet {
				t.Errorf("method = %s, want GET", r.Method)
			}
			_, _ = io.WriteString(w, `{"id":"user-1","email":"user@example.com","password_hash":"hash","role":"CUSTOMER"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewUserClient(server.URL, token)

	profile, err := client.Register(context.Background(), model.RegisterRequest{
		Email:    "user@example.com",
		Name:     "User",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if profile.ID != "user-1" {
		t.Fatalf("profile.ID = %q, want user-1", profile.ID)
	}

	credentials, err := client.Credentials(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	if credentials.ID != "user-1" {
		t.Fatalf("credentials.ID = %q, want user-1", credentials.ID)
	}
}
