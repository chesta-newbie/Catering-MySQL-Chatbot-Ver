CREATE TABLE stock_movements (
  id INT AUTO_INCREMENT PRIMARY KEY,
  ingredient_id INT NOT NULL,
  movement_date DATE NOT NULL,
  type VARCHAR(32) NOT NULL CHECK (type IN ('PURCHASE', 'USAGE', 'ADJUSTMENT')),
  quantity DECIMAL(18, 4) NOT NULL, -- PURCHASE (+), USAGE (-), ADJUSTMENT (+/-)
  total_cost DECIMAL(18, 2), -- filled for PURCHASE
  production_date DATE, -- filled for USAGE
  note TEXT,
  CHECK (
    type <> 'PURCHASE'
    OR quantity > 0
  ),
  CHECK (
    type <> 'USAGE'
    OR (
      quantity < 0
      AND production_date IS NOT NULL
    )
  ),
  FOREIGN KEY (ingredient_id) REFERENCES ingredients (id)
);

CREATE INDEX idx_stock_movements_ingredient_id ON stock_movements (ingredient_id);

CREATE INDEX idx_stock_movements_usage_date ON stock_movements (type, production_date);