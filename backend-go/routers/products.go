package routers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyta-backend/auth"
	"vyta-backend/models"
)

type ProductsRouter struct {
	DB *pgxpool.Pool
}

func NewProductsRouter(db *pgxpool.Pool) *ProductsRouter {
	return &ProductsRouter{DB: db}
}

func parseAttributes(data json.RawMessage) map[string]interface{} {
	if data == nil {
		return map[string]interface{}{}
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err == nil {
		return result
	}
	return map[string]interface{}{}
}

func (r *ProductsRouter) ListProducts(c *gin.Context) {
	ctx := context.Background()

	search := c.Query("search")
	inStockStr := c.Query("in_stock")

	conditions := []string{"TRUE"}
	var params []interface{}
	paramIdx := 1

	if search != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR brand ILIKE $%d OR category ILIKE $%d)", paramIdx, paramIdx, paramIdx))
		params = append(params, fmt.Sprintf("%%%s%%", search))
		paramIdx++
	}

	if inStockStr == "true" {
		conditions = append(conditions, fmt.Sprintf("stock_quantity > $%d", paramIdx))
		params = append(params, 0)
		paramIdx++
	}

	whereClause := joinStrings(conditions, " AND ")
	query := fmt.Sprintf("SELECT * FROM products WHERE %s ORDER BY name", whereClause)

	rows, err := r.DB.Query(ctx, query, params...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch products"})
		return
	}
	defer rows.Close()

	var results []models.ProductResponse
	for rows.Next() {
		var id, name, description, category, brand, price, imageURL interface{}
		var sku *string
		var stockQuantity, reorderLevel int
		var costPrice *float64
		var supplier *string
		var isActive bool
		var attributesData json.RawMessage

		err := rows.Scan(&id, &name, &description, &category, &brand, &price, &imageURL, &attributesData,
			&sku, &stockQuantity, &reorderLevel, &costPrice, &supplier, &isActive)
		if err != nil {
			continue
		}

		results = append(results, models.ProductResponse{
			ID:            fmt.Sprintf("%v", id),
			Name:          fmt.Sprintf("%v", name),
			Description:   strPtr(fmt.Sprintf("%v", description)),
			Category:      fmt.Sprintf("%v", category),
			Brand:         strPtr(fmt.Sprintf("%v", brand)),
			Price:         price.(float64),
			ImageURL:      strPtr(fmt.Sprintf("%v", imageURL)),
			Attributes:    parseAttributes(attributesData),
			SKU:           sku,
			StockQuantity: stockQuantity,
			ReorderLevel:  reorderLevel,
			CostPrice:     costPrice,
			Supplier:      supplier,
			IsActive:      isActive,
		})
	}

	if results == nil {
		results = []models.ProductResponse{}
	}

	c.JSON(http.StatusOK, results)
}

func (r *ProductsRouter) GetProduct(c *gin.Context) {
	productID := c.Param("product_id")
	ctx := context.Background()

	var id, name, description, category, brand, price, imageURL interface{}
	var sku *string
	var stockQuantity, reorderLevel int
	var costPrice *float64
	var supplier *string
	var isActive bool
	var attributesData json.RawMessage

	err := r.DB.QueryRow(ctx, "SELECT * FROM products WHERE id = $1", productID).Scan(
		&id, &name, &description, &category, &brand, &price, &imageURL, &attributesData,
		&sku, &stockQuantity, &reorderLevel, &costPrice, &supplier, &isActive)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, models.ProductResponse{
		ID:            fmt.Sprintf("%v", id),
		Name:          fmt.Sprintf("%v", name),
		Description:   strPtr(fmt.Sprintf("%v", description)),
		Category:      fmt.Sprintf("%v", category),
		Brand:         strPtr(fmt.Sprintf("%v", brand)),
		Price:         price.(float64),
		ImageURL:      strPtr(fmt.Sprintf("%v", imageURL)),
		Attributes:    parseAttributes(attributesData),
		SKU:           sku,
		StockQuantity: stockQuantity,
		ReorderLevel:  reorderLevel,
		CostPrice:     costPrice,
		Supplier:      supplier,
		IsActive:      isActive,
	})
}

func (r *ProductsRouter) RegisterRoutes(router *gin.RouterGroup) {
	productsGroup := router.Group("/products")
	{
		productsGroup.GET("", auth.AuthMiddleware(r.DB), r.ListProducts)
		productsGroup.GET("/:product_id", auth.AuthMiddleware(r.DB), r.GetProduct)
	}
}

func strPtr(s string) *string {
	return &s
}
