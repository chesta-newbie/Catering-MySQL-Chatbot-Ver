CREATE TABLE recipes (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL UNIQUE,
  type VARCHAR(32) NOT NULL CHECK (type IN ('PREPARED', 'COMPONENT', 'MENU')),
  yield_qty DECIMAL(18, 4) NOT NULL CHECK (yield_qty > 0), -- how much this recipe produces...
  yield_unit VARCHAR(100) NOT NULL -- ...'portion' / 'g' / 'ml'
);

CREATE TABLE recipe_items (
  id INT AUTO_INCREMENT PRIMARY KEY,
  recipe_id INT NOT NULL,
  ingredient_id INT NULL,
  sub_recipe_id INT NULL,
  quantity DECIMAL(18, 4) NOT NULL CHECK (quantity > 0),
  CHECK (
    (ingredient_id IS NULL) <> (sub_recipe_id IS NULL)
  ), -- exactly one
  CHECK (
    sub_recipe_id IS NULL OR sub_recipe_id <> recipe_id
  ), -- no direct self-reference
  FOREIGN KEY (recipe_id) REFERENCES recipes (id) ON DELETE CASCADE,
  FOREIGN KEY (ingredient_id) REFERENCES ingredients (id),
  FOREIGN KEY (sub_recipe_id) REFERENCES recipes (id)
);

CREATE INDEX idx_recipe_items_recipe_id ON recipe_items (recipe_id);