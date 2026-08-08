package database

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var pool *pgxpool.Pool

func GetPool() (*pgxpool.Pool, error) {
	if pool != nil {
		return pool, nil
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://postgres:password@localhost:5432/postgres"
	}
	databaseURL = strings.Replace(databaseURL, "+asyncpg", "", 1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse pool config: %w", err)
	}

	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	config.MaxConns = 10

	pool, err = pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}

func ClosePool() {
	if pool != nil {
		pool.Close()
		pool = nil
	}
}

func UpdateProductEmbedding(productID, embeddingStr string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := pool.Exec(ctx, "UPDATE products SET embedding = $1::vector WHERE id = $2", embeddingStr, productID)
	return err
}

func UpdateProfileEmbedding(userID, embeddingStr string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := pool.Exec(ctx, "UPDATE wellness_profiles SET profile_embedding = $1::vector WHERE user_id = $2", embeddingStr, userID)
	return err
}

func FindSimilarProducts(profileEmbeddingStr string, limit int) ([]map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := pool.Query(ctx, `
		SELECT id, name, description, category, brand, price, image_url, attributes,
		       1 - (embedding <=> $1::vector) AS similarity
		FROM products
		WHERE embedding IS NOT NULL
		ORDER BY embedding <=> $1::vector
		LIMIT $2
	`, profileEmbeddingStr, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var similarity float64
		var attributes json.RawMessage
		var id, name, description, category, brand, price, imageURL interface{}

		err := rows.Scan(&id, &name, &description, &category, &brand, &price, &imageURL, &attributes, &similarity)
		if err != nil {
			return nil, err
		}

		item := map[string]interface{}{
			"id":          fmt.Sprintf("%v", id),
			"name":        name,
			"description": description,
			"category":    category,
			"brand":       brand,
			"price":       price,
			"image_url":   fmt.Sprintf("%v", imageURL),
			"similarity":  similarity,
		}

		var attrs map[string]interface{}
		if err := json.Unmarshal(attributes, &attrs); err == nil {
			item["attributes"] = attrs
		}

		results = append(results, item)
	}
	return results, nil
}

func UpdateAllProductEmbeddings(embeddings []map[string]string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, item := range embeddings {
		_, err := pool.Exec(ctx, "UPDATE products SET embedding = $1::vector WHERE id = $2",
			item["embedding_str"], item["product_id"])
		if err != nil {
			return err
		}
	}
	return nil
}

func GetProductsWithoutEmbeddings() ([]map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := pool.Query(ctx, `SELECT id, name, description, category, brand, price, image_url, attributes FROM products WHERE embedding IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id, name, description, category, brand, price, imageURL interface{}
		var attributes json.RawMessage

		err := rows.Scan(&id, &name, &description, &category, &brand, &price, &imageURL, &attributes)
		if err != nil {
			return nil, err
		}

		item := map[string]interface{}{
			"id":          fmt.Sprintf("%v", id),
			"name":        name,
			"description": description,
			"category":    category,
			"brand":       brand,
			"price":       price,
			"image_url":   fmt.Sprintf("%v", imageURL),
		}

		var attrs map[string]interface{}
		if err := json.Unmarshal(attributes, &attrs); err == nil {
			item["attributes"] = attrs
		}

		results = append(results, item)
	}
	return results, nil
}

func GetProductCount() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var count int
	err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM products").Scan(&count)
	return count, err
}

func GetInventory(productID string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	row := pool.QueryRow(ctx, `SELECT id, name, sku, stock_quantity, reorder_level, is_active FROM products WHERE id = $1`, productID)

	var id, name interface{}
	var sku *string
	var stockQuantity, reorderLevel int
	var isActive bool

	err := row.Scan(&id, &name, &sku, &stockQuantity, &reorderLevel, &isActive)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":              fmt.Sprintf("%v", id),
		"name":            name,
		"sku":             sku,
		"stock_quantity":  stockQuantity,
		"reorder_level":   reorderLevel,
		"is_active":       isActive,
	}, nil
}

func AdjustInventory(productID string, quantityChange int, reason, transactionType, userID string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var newStock int
	err = tx.QueryRow(ctx, `UPDATE products SET stock_quantity = stock_quantity + $1 WHERE id = $2 RETURNING stock_quantity`,
		quantityChange, productID).Scan(&newStock)
	if err != nil {
		return nil, fmt.Errorf("Product not found")
	}

	_, err = tx.Exec(ctx, `INSERT INTO inventory_transactions (product_id, quantity_change, transaction_type, reason, created_by) VALUES ($1, $2, $3, $4, $5)`,
		productID, quantityChange, transactionType, reason, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"product_id":         productID,
		"new_stock_quantity": newStock,
	}, nil
}

func GetTransactions(productID *string, limit, offset int) ([]map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var rows pgx.Rows
	var err error

	if productID != nil {
		rows, err = pool.Query(ctx, `SELECT id, product_id, quantity_change, transaction_type, reason, created_at, created_by FROM inventory_transactions WHERE product_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
			*productID, limit, offset)
	} else {
		rows, err = pool.Query(ctx, `SELECT id, product_id, quantity_change, transaction_type, reason, created_at, created_by FROM inventory_transactions ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
			limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id, pid, txType interface{}
		var quantityChange int
		var reason, createdBy *string
		var createdAt *time.Time

		err := rows.Scan(&id, &pid, &quantityChange, &txType, &reason, &createdAt, &createdBy)
		if err != nil {
			return nil, err
		}

		item := map[string]interface{}{
			"id":               fmt.Sprintf("%v", id),
			"product_id":       fmt.Sprintf("%v", pid),
			"quantity_change":  quantityChange,
			"transaction_type": txType,
			"reason":           reason,
			"created_by":       createdBy,
		}
		if createdAt != nil {
			item["created_at"] = createdAt.Format(time.RFC3339)
		}
		results = append(results, item)
	}
	return results, nil
}

func GetLowStockProducts(threshold *int) ([]map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var rows pgx.Rows
	var err error

	if threshold != nil {
		rows, err = pool.Query(ctx, `SELECT id, name, sku, stock_quantity, reorder_level, is_active FROM products WHERE stock_quantity <= $1 AND is_active = TRUE ORDER BY stock_quantity ASC`,
			*threshold)
	} else {
		rows, err = pool.Query(ctx, `SELECT id, name, sku, stock_quantity, reorder_level, is_active FROM products WHERE stock_quantity <= reorder_level AND is_active = TRUE ORDER BY stock_quantity ASC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id, name interface{}
		var sku *string
		var stockQuantity, reorderLevel int
		var isActive bool

		err := rows.Scan(&id, &name, &sku, &stockQuantity, &reorderLevel, &isActive)
		if err != nil {
			return nil, err
		}

		results = append(results, map[string]interface{}{
			"id":              fmt.Sprintf("%v", id),
			"name":            name,
			"sku":             sku,
			"stock_quantity":  stockQuantity,
			"reorder_level":   reorderLevel,
			"is_active":       isActive,
		})
	}
	return results, nil
}
