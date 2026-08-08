package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"vyta-backend/auth"
	"vyta-backend/database"
	"vyta-backend/embeddings"
	"vyta-backend/models"
	"vyta-backend/r2"
	"vyta-backend/routers"
)

type RateLimiter struct {
	maxRequests int
	window      time.Duration
	requests    map[string][]time.Time
	mu          sync.RWMutex
}

func NewRateLimiter(maxRequests int, windowSeconds int) *RateLimiter {
	return &RateLimiter{
		maxRequests: maxRequests,
		window:      time.Duration(windowSeconds) * time.Second,
		requests:    make(map[string][]time.Time),
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	// Clean old entries
	times := rl.requests[key]
	var valid []time.Time
	for _, t := range times {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	rl.requests[key] = valid

	if len(valid) >= rl.maxRequests {
		return false
	}

	rl.requests[key] = append(rl.requests[key], now)
	return true
}

func getClientIP(c *gin.Context) string {
	forwarded := c.GetHeader("X-Forwarded-For")
	if forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}
	return c.ClientIP()
}

func backfillEmbeddings() {
	_, err := database.GetPool()
	if err != nil {
		log.Printf("Failed to get pool for backfill: %v", err)
		return
	}

	missing, err := database.GetProductsWithoutEmbeddings()
	if err != nil || len(missing) == 0 {
		return
	}

	var embList []map[string]string
	for _, prod := range missing {
		vec := embeddings.EmbedProduct(prod)
		embList = append(embList, map[string]string{
			"product_id":    fmt.Sprintf("%v", prod["id"]),
			"embedding_str": embeddings.FormatVectorForPgvector(vec),
		})
	}

	_ = database.UpdateAllProductEmbeddings(embList)
	log.Printf("Backfilled embeddings for %d products", len(embList))
}

func main() {
	// Load .env file
	_ = godotenv.Load()

	// Initialize auth
	auth.Init()

	// Initialize database pool
	pool, err := database.GetPool()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.ClosePool()

	// Initialize R2 client
	r2.Init()
	if r2.GetClient() != nil {
		log.Println("Cloudflare R2 client initialized")
	}

	// Backfill missing embeddings
	backfillEmbeddings()

	// Setup Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// CORS
	allowedOrigins := []string{"http://localhost:5173", "http://localhost:3000"}
	if corsOrigins := os.Getenv("CORS_ORIGINS"); corsOrigins != "" {
		allowedOrigins = strings.Split(corsOrigins, ",")
		for i := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(allowedOrigins[i])
		}
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Rate limiting middleware for verify-qr
	rateLimiter := NewRateLimiter(10, 60)
	router.Use(func(c *gin.Context) {
		if c.Request.URL.Path == "/api/v1/auth/verify-qr" && c.Request.Method == "POST" {
			clientIP := getClientIP(c)
			if !rateLimiter.Allow(clientIP) {
				c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
					Detail: "Too many QR verification attempts. Please try again later.",
				})
				c.Abort()
				return
			}
		}
		c.Next()
	})

	// Health check
	router.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, models.HealthResponse{Status: "ok"})
	})

	// Password reset redirect page
	router.GET("/auth/callback", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>Redirecting...</title></head>
<body>
<p style="font-family:sans-serif;text-align:center;margin-top:40px;">Redirecting to VYTA app...</p>
<script>
(function(){
  var hash = window.location.hash;
  var token = '';
  if (hash) {
    var params = new URLSearchParams(hash.substring(1));
    token = params.get('access_token') || '';
  }
  var appUrl = 'com.vyta.vyta_mobile://reset-password';
  if (token) {
    appUrl += '#access_token=' + encodeURIComponent(token);
    var refreshToken = params.get('refresh_token');
    if (refreshToken) appUrl += '&refresh_token=' + encodeURIComponent(refreshToken);
    appUrl += '&token_type=bearer&type=recovery';
  }
  window.location.replace(appUrl);
})();
</script>
</body>
</html>`))
	})

	// API v1 routes
	api := router.Group("/api/v1")

	// Register all routers
	authRouter := routers.NewAuthRouter(pool)
	authRouter.RegisterRoutes(api)

	profileRouter := routers.NewProfileRouter(pool)
	profileRouter.RegisterRoutes(api)

	recommendationsRouter := routers.NewRecommendationsRouter(pool)
	recommendationsRouter.RegisterRoutes(api)

	productsRouter := routers.NewProductsRouter(pool)
	productsRouter.RegisterRoutes(api)

	advertisementsRouter := routers.NewAdvertisementsRouter(pool)
	advertisementsRouter.RegisterRoutes(api)

	inventoryRouter := routers.NewInventoryRouter(pool)
	inventoryRouter.RegisterRoutes(api)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("Starting VYTA Go backend on port %s", port)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	<-quit
	log.Println("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
