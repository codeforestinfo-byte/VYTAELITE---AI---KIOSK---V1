-- Migration 007: Add inventory analytics support
-- Adds stock_value computed column and low_stock_products view

-- 1. Add computed stock_value column (price * stock_quantity)
ALTER TABLE products ADD COLUMN IF NOT EXISTS stock_value NUMERIC(12,2)
  GENERATED ALWAYS AS (COALESCE(price, 0) * COALESCE(stock_quantity, 0)) STORED;

-- 2. Create a view for low stock products (stock below reorder level)
CREATE OR REPLACE VIEW low_stock_products AS
SELECT
  p.id,
  p.name,
  p.category,
  p.brand,
  p.price,
  p.sku,
  p.stock_quantity,
  p.reorder_level,
  p.cost_price,
  p.supplier,
  p.is_active,
  (p.reorder_level - p.stock_quantity) AS units_needed,
  p.created_at
FROM products p
WHERE p.stock_quantity < p.reorder_level
  AND p.is_active = true
ORDER BY (p.reorder_level - p.stock_quantity) DESC;

-- 3. Create a view for inventory summary by category
CREATE OR REPLACE VIEW inventory_by_category AS
SELECT
  category,
  COUNT(*) AS product_count,
  SUM(stock_quantity) AS total_stock,
  SUM(stock_value) AS total_value,
  AVG(price) AS avg_price,
  SUM(CASE WHEN stock_quantity = 0 THEN 1 ELSE 0 END) AS out_of_stock_count,
  SUM(CASE WHEN stock_quantity < reorder_level AND stock_quantity > 0 THEN 1 ELSE 0 END) AS low_stock_count
FROM products
WHERE is_active = true
GROUP BY category
ORDER BY total_value DESC;
