package r2

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

type Client struct {
	Endpoint    string
	Bucket      string
	AccessKey   string
	SecretKey   string
	PublicURL   string
	HTTPClient  *http.Client
}

var client *Client

func Init() {
	endpoint := os.Getenv("R2_ENDPOINT")
	bucket := os.Getenv("R2_BUCKET")
	accessKey := os.Getenv("R2_ACCESS_KEY_ID")
	secretKey := os.Getenv("R2_SECRET_ACCESS_KEY")
	publicURL := os.Getenv("R2_PUBLIC_URL")

	if endpoint == "" || bucket == "" || accessKey == "" || secretKey == "" {
		return
	}

	client = &Client{
		Endpoint:   endpoint,
		Bucket:     bucket,
		AccessKey:  accessKey,
		SecretKey:  secretKey,
		PublicURL:  publicURL,
		HTTPClient: &http.Client{Timeout: 60 * time.Second},
	}
}

func GetClient() *Client {
	return client
}

func (c *Client) GetPublicURL(key string) string {
	if c.PublicURL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimRight(c.PublicURL, "/"), key)
	}
	return fmt.Sprintf("%s/%s/%s", strings.TrimRight(c.Endpoint, "/"), c.Bucket, key)
}

func (c *Client) Upload(key string, body []byte, contentType string) error {
	url := fmt.Sprintf("%s/%s/%s", strings.TrimRight(c.Endpoint, "/"), c.Bucket, key)

	req, err := http.NewRequest("PUT", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Length", fmt.Sprintf("%d", len(body)))

	if err := c.signRequest(req); err != nil {
		return fmt.Errorf("sign request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed (%d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

func (c *Client) Download(key string) ([]byte, error) {
	url := fmt.Sprintf("%s/%s/%s", strings.TrimRight(c.Endpoint, "/"), c.Bucket, key)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if err := c.signRequest(req); err != nil {
		return nil, fmt.Errorf("sign request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("download failed (%d)", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (c *Client) DownloadTo(key string, w io.Writer) error {
	url := fmt.Sprintf("%s/%s/%s", strings.TrimRight(c.Endpoint, "/"), c.Bucket, key)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	if err := c.signRequest(req); err != nil {
		return fmt.Errorf("sign request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("download failed (%d)", resp.StatusCode)
	}

	_, err = io.Copy(w, resp.Body)
	return err
}

func (c *Client) Delete(key string) error {
	url := fmt.Sprintf("%s/%s/%s", strings.TrimRight(c.Endpoint, "/"), c.Bucket, key)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	if err := c.signRequest(req); err != nil {
		return fmt.Errorf("sign request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 && resp.StatusCode != 404 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed (%d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

func (c *Client) GetContentType(key string) string {
	lower := strings.ToLower(key)
	if strings.HasSuffix(lower, ".mp4") || strings.HasSuffix(lower, ".webm") || strings.HasSuffix(lower, ".mov") {
		return "video/mp4"
	}
	if strings.HasSuffix(lower, ".png") {
		return "image/png"
	}
	if strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") {
		return "image/jpeg"
	}
	if strings.HasSuffix(lower, ".gif") {
		return "image/gif"
	}
	if strings.HasSuffix(lower, ".webp") {
		return "image/webp"
	}
	if strings.HasSuffix(lower, ".svg") {
		return "image/svg+xml"
	}
	return "application/octet-stream"
}

func (c *Client) signRequest(req *http.Request) error {
	now := time.Now().UTC()
	dateStr := now.Format("20060102")
	datetimeStr := now.Format("20060102T150405Z")

	req.Header.Set("X-Amz-Date", datetimeStr)
	req.Header.Set("X-Amz-Content-Sha256", "UNSIGNED-PAYLOAD")

	// Parse host from endpoint
	host := req.URL.Host
	req.Header.Set("Host", host)

	// Build canonical request
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:UNSIGNED-PAYLOAD\nx-amz-date:%s\n", host, datetimeStr)

	// Canonical query string
	canonicalQueryString := req.URL.RawQuery

	// Payload hash
	payloadHash := "UNSIGNED-PAYLOAD"

	// Path
	path := req.URL.Path
	if path == "" {
		path = "/"
	}

	canonicalRequest := strings.Join([]string{
		req.Method,
		path,
		canonicalQueryString,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	// Hash canonical request
	crHash := sha256.Sum256([]byte(canonicalRequest))
	crHashHex := hex.EncodeToString(crHash[:])

	// String to sign
	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStr, "auto")
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", datetimeStr, credentialScope, crHashHex)

	// Signing key
	secretDate := hmacSHA256([]byte("AWS4"+c.SecretKey), dateStr)
	secretRegion := hmacSHA256(secretDate, "auto")
	secretService := hmacSHA256(secretRegion, "s3")
	secretSigning := hmacSHA256(secretService, "aws4_request")

	signature := hex.EncodeToString(hmacSHA256(secretSigning, stringToSign))

	authorization := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.AccessKey, credentialScope, signedHeaders, signature)
	req.Header.Set("Authorization", authorization)

	return nil
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func IsAdFile(filename string) bool {
	ext := strings.ToLower(filename)
	extensions := []string{".mp4", ".webm", ".mov", ".avi", ".mkv", ".m4v", ".jpg", ".jpeg", ".png", ".gif", ".webp"}
	for _, e := range extensions {
		if strings.HasSuffix(ext, e) {
			return true
		}
	}
	return false
}

func (c *Client) List(prefix string) ([]string, error) {
	url := fmt.Sprintf("%s/%s?list-type=2&prefix=%s&max-keys=10", strings.TrimRight(c.Endpoint, "/"), c.Bucket, prefix)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if err := c.signRequest(req); err != nil {
		return nil, fmt.Errorf("sign request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var keys []string
	contents := string(body)
	// Simple XML parsing for ListBucketResult contents
	for {
		start := strings.Index(contents, "<Key>")
		if start == -1 {
			break
		}
		end := strings.Index(contents[start:], "</Key>")
		if end == -1 {
			break
		}
		key := contents[start+5 : start+end]
		keys = append(keys, key)
		contents = contents[start+end+6:]
	}

	return keys, nil
}

func SortKeys(params map[string]string) []string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
