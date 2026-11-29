CREATE TABLE orders (
  id INT AUTO_INCREMENT PRIMARY KEY,
  customer_name VARCHAR(255) NOT NULL,
  event_date DATE NOT NULL,
  production_date DATE NOT NULL, -- default in app: = event_date
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CHECK (production_date <= event_date)
);

CREATE INDEX idx_orders_production_date ON orders (production_date);

CREATE TABLE order_items (
  order_id INT NOT NULL,
  menu_id INT NOT NULL, -- recipe of type MENU
  portions INT NOT NULL CHECK (portions > 0),
  PRIMARY KEY (order_id, menu_id),
  FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE,
  FOREIGN KEY (menu_id) REFERENCES recipes (id)
);