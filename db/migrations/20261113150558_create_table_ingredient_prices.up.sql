CREATE TABLE ingredient_prices (
  id INT AUTO_INCREMENT PRIMARY KEY,
  ingredient_id INT NOT NULL,
  price_per_purchase_unit DECIMAL(18, 2) NOT NULL CHECK (price_per_purchase_unit >= 0),
  effective_from DATE NOT NULL,
  UNIQUE (ingredient_id, effective_from),
  FOREIGN KEY (ingredient_id) REFERENCES ingredients (id)
);