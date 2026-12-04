package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/Raditfiransah/orderflow/auth-service/internal/model"
	"github.com/Raditfiransah/orderflow/auth-service/internal/service"
	"github.com/Raditfiransah/orderflow/contracts/middleware"
	"net/http"
	"net/url"
	"time"
)

type UserClient struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewUserClient(baseURL, token string) *UserClient {
	return &UserClient{baseURL: baseURL, token: token, client: &http.Client{Timeout: 5 * time.Second}}
}
func (c *UserClient) Register(ctx context.Context, req model.RegisterRequest) (service.UserProfile, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return service.UserProfile{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/users", bytes.NewReader(body))
	if err != nil {
		return service.UserProfile{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set(middleware.InternalTokenHeader, c.token)
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return service.UserProfile{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return service.UserProfile{}, fmt.Errorf("user service returned %s", resp.Status)
	}
	var user service.UserProfile
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return service.UserProfile{}, err
	}
	return user, nil
}
func (c *UserClient) Credentials(ctx context.Context, email string) (model.UserCredentials, error) {
	var out model.UserCredentials
	err := c.get(ctx, "/internal/users/by-email/"+url.PathEscape(email), &out)
	return out, err
}
func (c *UserClient) CredentialsByID(ctx context.Context, id string) (model.UserCredentials, error) {
	var out model.UserCredentials
	err := c.get(ctx, "/internal/users/"+url.PathEscape(id)+"/credentials", &out)
	return out, err
}
func (c *UserClient) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set(middleware.InternalTokenHeader, c.token)
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("user service returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
