package auth

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	firebaseCerts   = make(map[string]*rsa.PublicKey)
	firebaseCertsMu sync.RWMutex
	firebaseCertsAt time.Time
)

type firebaseCertResponse map[string]string

type FirebaseClaims struct {
	jwt.RegisteredClaims
	Email string `json:"email,omitempty"`
	Phone string `json:"phone_number,omitempty"`
	Sub   string `json:"sub"`
	Name  string `json:"name,omitempty"`
}

func loadFirebaseCerts() error {
	firebaseCertsMu.RLock()
	if time.Since(firebaseCertsAt) < 12*time.Hour && len(firebaseCerts) > 0 {
		firebaseCertsMu.RUnlock()
		return nil
	}
	firebaseCertsMu.RUnlock()

	firebaseCertsMu.Lock()
	defer firebaseCertsMu.Unlock()

	resp, err := http.Get("https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com")
	if err != nil {
		return fmt.Errorf("failed to fetch Firebase certs: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var certs firebaseCertResponse
	if err := json.Unmarshal(body, &certs); err != nil {
		return err
	}

	newCerts := make(map[string]*rsa.PublicKey)
	for kid, certPEM := range certs {
		block, _ := pem.Decode([]byte(certPEM))
		if block == nil {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			continue
		}
		if rsaKey, ok := cert.PublicKey.(*rsa.PublicKey); ok {
			newCerts[kid] = rsaKey
		}
	}

	firebaseCerts = newCerts
	firebaseCertsAt = time.Now()
	return nil
}

func VerifyFirebaseIDToken(idToken string) (*FirebaseClaims, error) {
	if err := loadFirebaseCerts(); err != nil {
		return nil, fmt.Errorf("failed to load Firebase certificates: %w", err)
	}

	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("failed to decode token header: %w", err)
	}

	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("failed to parse token header: %w", err)
	}

	firebaseCertsMu.RLock()
	publicKey, ok := firebaseCerts[header.Kid]
	firebaseCertsMu.RUnlock()

	if !ok || publicKey == nil {
		// Refresh certs and try again
		if err := loadFirebaseCerts(); err != nil {
			return nil, err
		}
		firebaseCertsMu.RLock()
		publicKey, ok = firebaseCerts[header.Kid]
		firebaseCertsMu.RUnlock()
		if !ok || publicKey == nil {
			return nil, fmt.Errorf("unknown key ID: %s", header.Kid)
		}
	}

	claims := &FirebaseClaims{}
	token, err := jwt.ParseWithClaims(idToken, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
