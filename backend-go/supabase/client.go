package supabase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Client struct {
	URL    string
	Key    string
	client *http.Client
}

func NewClient() *Client {
	return &Client{
		URL:    os.Getenv("SUPABASE_URL"),
		Key:    os.Getenv("SUPABASE_KEY"),
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func NewAdminClient() *Client {
	key := os.Getenv("SUPABASE_SECRET_KEY")
	if key == "" {
		return NewClient()
	}
	return &Client{
		URL:    os.Getenv("SUPABASE_URL"),
		Key:    key,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

type AuthUser struct {
	ID       string                 `json:"id"`
	Email    string                 `json:"email"`
	UserData map[string]interface{} `json:"user_metadata"`
}

type AuthResponse struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token"`
	User         *AuthUser `json:"user"`
	Error        string    `json:"msg"`
	Desc         string    `json:"error_description"`
}

func (r *AuthResponse) GetAccessToken() string {
	return r.AccessToken
}

type SignUpRequest struct {
	Email    string                 `json:"email"`
	Password string                 `json:"password"`
	Data     map[string]interface{} `json:"data,omitempty"`
}

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TokenExchangeRequest struct {
	IDToken  string `json:"id_token"`
	Provider string `json:"provider"`
}

type ResetPasswordRequest struct {
	Email string `json:"email"`
}

func (c *Client) SignUp(email, password, fullName string) (*AuthResponse, error) {
	reqBody := SignUpRequest{
		Email:    email,
		Password: password,
	}
	if fullName != "" {
		reqBody.Data = map[string]interface{}{
			"full_name": fullName,
		}
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/auth/v1/signup", c.URL), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Content-Type", "application/json")

	return c.doAuthRequest(req)
}

func (c *Client) SignInWithPassword(email, password string) (*AuthResponse, error) {
	body, err := json.Marshal(SignInRequest{Email: email, Password: password})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/auth/v1/token?grant_type=password", c.URL), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Content-Type", "application/json")

	return c.doAuthRequest(req)
}

func (c *Client) ExchangeIDToken(idToken, provider string) (*AuthResponse, error) {
	body, err := json.Marshal(TokenExchangeRequest{IDToken: idToken, Provider: provider})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/auth/v1/token?grant_type=id_token", c.URL), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Content-Type", "application/json")

	return c.doAuthRequest(req)
}

func (c *Client) GetUser(accessToken string) (*AuthUser, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/auth/v1/user", c.URL), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("invalid token")
	}

	var user AuthUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) ResetPasswordEmail(email string) error {
	body, err := json.Marshal(map[string]string{
		"email": email,
	})
	if err != nil {
		return err
	}

	recoverURL := fmt.Sprintf("%s/auth/v1/recover?redirect_to=%s", c.URL, "https://vyta-backend.fly.dev/auth/callback")
	req, err := http.NewRequest("POST", recoverURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("password reset failed: %s", string(bodyBytes))
	}
	return nil
}

func (c *Client) UpdatePassword(recoveryToken, newPassword string) error {
	body, _ := json.Marshal(map[string]string{"password": newPassword})

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/auth/v1/user", c.URL), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", recoveryToken))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update password: %s", string(bodyBytes))
	}
	return nil
}

func (c *Client) UploadFile(bucket, filePath string, content []byte, contentType string) error {
	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", c.URL, bucket, filePath)
	req, err := http.NewRequest("POST", url, bytes.NewReader(content))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Key))
	req.Header.Set("Content-Type", contentType)

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed: %s", string(bodyBytes))
	}
	return nil
}

func (c *Client) DeleteFile(bucket, filePath string) error {
	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", c.URL, bucket, filePath)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Key))

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *Client) CreateBucketIfNotExists(bucket string) error {
	url := fmt.Sprintf("%s/storage/v1/bucket", c.URL)
	body, _ := json.Marshal(map[string]interface{}{
		"id":    bucket,
		"name":  bucket,
		"public": true,
	})
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Key))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 409 {
		return nil
	}

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("create bucket failed: %s", string(bodyBytes))
	}
	return nil
}

func (c *Client) doAuthRequest(req *http.Request) (*AuthResponse, error) {
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		detail := authResp.Error
		if detail == "" {
			detail = authResp.Desc
		}
		if detail == "" {
			detail = "Authentication failed"
		}
		return nil, fmt.Errorf(detail)
	}

	return &authResp, nil
}
