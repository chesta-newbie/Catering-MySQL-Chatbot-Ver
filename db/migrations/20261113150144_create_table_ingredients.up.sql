CREATE TABLE ingredients (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL UNIQUE,
  base_unit VARCHAR(32) NOT NULL CHECK (base_unit IN ('g', 'ml', 'pcs')),
  purchase_unit VARCHAR(255) NOT NULL, -- 'sack 5 kg', 'pouch 2 L', 'kg'
  base_qty_per_purchase_unit DECIMAL(18, 4) NOT NULL CHECK (base_qty_per_purchase_unit > 0) -- 5000 (g), 2000 (ml), 1000 (g)
);