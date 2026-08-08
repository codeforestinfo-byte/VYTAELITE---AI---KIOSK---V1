package routers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyta-backend/auth"
	"vyta-backend/database"
	"vyta-backend/models"
)

type InventoryRouter struct {
	DB *pgxpool.Pool
}

func NewInventoryRouter(db *pgxpool.Pool) *InventoryRouter {
	return &InventoryRouter{DB: db}
}

func (r *InventoryRouter) ListLowStock(c *gin.Context) {
	thresholdStr := c.Query("threshold")
	var threshold *int
	if thresholdStr != "" {
		if t, err := strconv.Atoi(thresholdStr); err == nil {
			threshold = &t
		}
	}

	products, err := database.GetLowStockProducts(threshold)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch low stock products"})
		return
	}

	var results []models.InventoryInfo
	for _, p := range products {
		info := models.InventoryInfo{
			Name:           p["name"].(string),
			StockQuantity:  p["stock_quantity"].(int),
			ReorderLevel:   p["reorder_level"].(int),
			IsActive:       p["is_active"].(bool),
		}
		if id, ok := p["id"].(string); ok {
			info.ProductID = id
		} else {
			info.ProductID = ""
		}
		if sku, ok := p["sku"].(*string); ok {
			info.SKU = sku
		}
		results = append(results, info)
	}

	if results == nil {
		results = []models.InventoryInfo{}
	}

	c.JSON(http.StatusOK, results)
}

func (r *InventoryRouter) ListTransactions(c *gin.Context) {
	productIDStr := c.Query("product_id")
	var productID *string
	if productIDStr != "" {
		productID = &productIDStr
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, _ := strconv.Atoi(limitStr)
	if limit < 1 || limit > 200 {
		limit = 50
	}

	offsetStr := c.DefaultQuery("offset", "0")
	offset, _ := strconv.Atoi(offsetStr)
	if offset < 0 {
		offset = 0
	}

	txns, err := database.GetTransactions(productID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch transactions"})
		return
	}

	var results []models.InventoryTransaction
	for _, t := range txns {
		txn := models.InventoryTransaction{
			QuantityChange:  t["quantity_change"].(int),
			TransactionType: t["transaction_type"].(string),
		}

		if id, ok := t["id"].(string); ok {
			txn.ID = id
		}
		if pid, ok := t["product_id"].(string); ok {
			txn.ProductID = pid
		}
		if reason, ok := t["reason"].(*string); ok {
			txn.Reason = reason
		}
		if createdAt, ok := t["created_at"].(*string); ok {
			txn.CreatedAt = createdAt
		}
		if createdBy, ok := t["created_by"].(*string); ok {
			txn.CreatedBy = createdBy
		}

		results = append(results, txn)
	}

	if results == nil {
		results = []models.InventoryTransaction{}
	}

	c.JSON(http.StatusOK, results)
}

func (r *InventoryRouter) GetStockInfo(c *gin.Context) {
	productID := c.Param("product_id")

	info, err := database.GetInventory(productID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Product not found"})
		return
	}

	resp := models.InventoryInfo{
		Name:           info["name"].(string),
		StockQuantity:  info["stock_quantity"].(int),
		ReorderLevel:   info["reorder_level"].(int),
		IsActive:       info["is_active"].(bool),
	}
	if id, ok := info["id"].(string); ok {
		resp.ProductID = id
	}
	if sku, ok := info["sku"].(*string); ok {
		resp.SKU = sku
	}

	c.JSON(http.StatusOK, resp)
}

func (r *InventoryRouter) AdjustStock(c *gin.Context) {
	productID := c.Param("product_id")

	var data models.InventoryAdjustmentRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	if data.ProductID != productID {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Product ID mismatch"})
		return
	}

	userID, _ := auth.GetCurrentUser(c)

	reason := "Manual adjustment"
	if data.Reason != nil && *data.Reason != "" {
		reason = *data.Reason
	}

	result, err := database.AdjustInventory(productID, data.QuantityChange, reason, data.TransactionType, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (r *InventoryRouter) RegisterRoutes(router *gin.RouterGroup) {
	invGroup := router.Group("/inventory")
	{
		invGroup.GET("/low-stock", auth.AuthMiddleware(r.DB), auth.RequireAdmin(r.DB), r.ListLowStock)
		invGroup.GET("/transactions", auth.AuthMiddleware(r.DB), auth.RequireAdmin(r.DB), r.ListTransactions)
		invGroup.GET("/:product_id", auth.AuthMiddleware(r.DB), r.GetStockInfo)
		invGroup.PATCH("/:product_id", auth.AuthMiddleware(r.DB), auth.RequireAdmin(r.DB), r.AdjustStock)
	}
}
