-- =============================================================================
-- Katering Dapur Ibu - Demo Seed Data (MySQL / MariaDB)
-- Safely re-runnable: truncates all tables and resets auto_increment.
-- =============================================================================

SET FOREIGN_KEY_CHECKS = 0;
TRUNCATE TABLE order_items;
TRUNCATE TABLE orders;
TRUNCATE TABLE stock_movements;
TRUNCATE TABLE recipe_items;
TRUNCATE TABLE recipes;
TRUNCATE TABLE ingredient_prices;
TRUNCATE TABLE ingredients;
TRUNCATE TABLE users;
SET FOREIGN_KEY_CHECKS = 1;

-- -----------------------------------------------------------------------------
-- 0. Users (default OWNER + 1 STAFF account; password for both: 12345678)
-- -----------------------------------------------------------------------------
INSERT INTO users (name, email, password, role) VALUES
  ('Owner',       'admin@gmail.com', '$2a$10$ejHKyDU3CDUcZK0mFE.IwumAUj7vfY55BxND2hZDKob3fCcBC53ty', 'OWNER'),
  ('Staff Dapur', 'staff@gmail.com', '$2a$10$ejHKyDU3CDUcZK0mFE.IwumAUj7vfY55BxND2hZDKob3fCcBC53ty', 'STAFF');

-- -----------------------------------------------------------------------------
-- 1. Ingredients (15 common Indonesian catering ingredients)
--    base_unit IN ('g', 'ml', 'pcs'), base_qty_per_purchase_unit > 0 (integer)
-- -----------------------------------------------------------------------------
INSERT INTO ingredients (name, base_unit, purchase_unit, base_qty_per_purchase_unit) VALUES
  ('Beras',         'g',   'karung 5 kg',   5000),
  ('Ayam Potong',   'g',   'ekor 1 kg',     1000),
  ('Daging Sapi',   'g',   'pack 1 kg',     1000),
  ('Telur Ayam',    'pcs', 'tray 30 butir', 30),
  ('Minyak Goreng', 'ml',  'pouch 2 L',     2000),
  ('Santan',        'ml',  'kotak 1 L',     1000),
  ('Cabai Merah',   'g',   'kg',            1000),
  ('Bawang Merah',  'g',   'kg',            1000),
  ('Bawang Putih',  'g',   'kg',            1000),
  ('Kunyit',        'g',   'kg',            1000),
  ('Kecap Manis',   'ml',  'botol 600 ml',  600),
  ('Gula & Garam',  'g',   'pack 1 kg',     1000),
  ('Daun Salam',    'pcs', 'ikat 20 lbr',   20),
  ('Kemasan Box',   'pcs', 'pack 50 pcs',   50),
  ('Daun Pandan',   'pcs', 'ikat 10 lbr',   10);  -- intentionally unpriced for incomplete-price demo

-- -----------------------------------------------------------------------------
-- 2. Ingredient Prices (IDR per purchase_unit, effective_from in the past)
--    - 'Beras' and 'Cabai Merah' include historical price changes.
--    - 'Daun Pandan' is intentionally omitted to demo incomplete HPP warnings.
-- -----------------------------------------------------------------------------
INSERT INTO ingredient_prices (ingredient_id, price_per_purchase_unit, effective_from)
SELECT i.id, v.price, v.effective_from
FROM (
  SELECT 'Beras' AS name,          68000 AS price, DATE_SUB(CURDATE(), INTERVAL 60 DAY) AS effective_from UNION ALL
  SELECT 'Beras',                  72000,          DATE_SUB(CURDATE(), INTERVAL 20 DAY) UNION ALL
  SELECT 'Ayam Potong',            38000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Daging Sapi',           135000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Telur Ayam',             54000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Minyak Goreng',          36000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Santan',                 28000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Cabai Merah',            42000,          DATE_SUB(CURDATE(), INTERVAL 45 DAY) UNION ALL
  SELECT 'Cabai Merah',            48000,          DATE_SUB(CURDATE(), INTERVAL 15 DAY) UNION ALL
  SELECT 'Bawang Merah',           40000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Bawang Putih',           38000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Kunyit',                 18000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Kecap Manis',            22000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Gula & Garam',           18000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Daun Salam',              5000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY) UNION ALL
  SELECT 'Kemasan Box',            45000,          DATE_SUB(CURDATE(), INTERVAL 30 DAY)
) AS v
JOIN ingredients i ON i.name = v.name;

-- -----------------------------------------------------------------------------
-- 3. Recipes (PREPARED, COMPONENT, and MENU)
--    MENU recipes strictly use yield_qty = 1 and yield_unit = 'portion'.
--    4 core menus have complete pricing (including 3-level Nasi Box Ayam Bakar);
--    'Paket Nasi Uduk' includes 'Daun Pandan' to demo incomplete HPP warnings.
-- -----------------------------------------------------------------------------
INSERT INTO recipes (name, type, yield_qty, yield_unit) VALUES
  ('Bumbu Dasar Kuning',   'PREPARED',  1000, 'g'),
  ('Sambal Goreng',        'PREPARED',  1000, 'g'),
  ('Ayam Ungkep Kuning',   'COMPONENT',   10, 'portion'),
  ('Nasi Box Ayam Bakar',  'MENU',         1, 'portion'),
  ('Nasi Box Ayam Kremes', 'MENU',         1, 'portion'),
  ('Paket Nasi Rendang',   'MENU',         1, 'portion'),
  ('Nasi Box Telur Balado','MENU',         1, 'portion'),
  ('Paket Nasi Uduk',      'MENU',         1, 'portion');

-- 3a. Recipe Items -> Raw Ingredients
INSERT INTO recipe_items (recipe_id, ingredient_id, sub_recipe_id, quantity)
SELECT r.id, i.id, NULL, v.qty
FROM (
  -- Bumbu Dasar Kuning (yield 1000 g)
  SELECT 'Bumbu Dasar Kuning' AS recipe_name, 'Bawang Merah' AS ingredient_name,  250 AS qty UNION ALL
  SELECT 'Bumbu Dasar Kuning',    'Bawang Putih',  150 UNION ALL
  SELECT 'Bumbu Dasar Kuning',    'Kunyit',        120 UNION ALL
  SELECT 'Bumbu Dasar Kuning',    'Minyak Goreng', 150 UNION ALL
  SELECT 'Bumbu Dasar Kuning',    'Gula & Garam',   50 UNION ALL

  -- Sambal Goreng (yield 1000 g)
  SELECT 'Sambal Goreng',         'Cabai Merah',   400 UNION ALL
  SELECT 'Sambal Goreng',         'Bawang Merah',  200 UNION ALL
  SELECT 'Sambal Goreng',         'Bawang Putih',  100 UNION ALL
  SELECT 'Sambal Goreng',         'Minyak Goreng', 200 UNION ALL
  SELECT 'Sambal Goreng',         'Gula & Garam',   60 UNION ALL

  -- Ayam Ungkep Kuning (yield 10 portions)
  SELECT 'Ayam Ungkep Kuning',    'Ayam Potong',  1200 UNION ALL
  SELECT 'Ayam Ungkep Kuning',    'Santan',        250 UNION ALL
  SELECT 'Ayam Ungkep Kuning',    'Daun Salam',      4 UNION ALL

  -- Nasi Box Ayam Bakar (yield 1 portion)
  SELECT 'Nasi Box Ayam Bakar',   'Beras',         150 UNION ALL
  SELECT 'Nasi Box Ayam Bakar',   'Kecap Manis',    20 UNION ALL
  SELECT 'Nasi Box Ayam Bakar',   'Kemasan Box',     1 UNION ALL

  -- Nasi Box Ayam Kremes (yield 1 portion)
  SELECT 'Nasi Box Ayam Kremes',  'Beras',         150 UNION ALL
  SELECT 'Nasi Box Ayam Kremes',  'Ayam Potong',   150 UNION ALL
  SELECT 'Nasi Box Ayam Kremes',  'Minyak Goreng',  40 UNION ALL
  SELECT 'Nasi Box Ayam Kremes',  'Kemasan Box',     1 UNION ALL

  -- Paket Nasi Rendang (yield 1 portion)
  SELECT 'Paket Nasi Rendang',    'Beras',         150 UNION ALL
  SELECT 'Paket Nasi Rendang',    'Daging Sapi',   150 UNION ALL
  SELECT 'Paket Nasi Rendang',    'Santan',        100 UNION ALL
  SELECT 'Paket Nasi Rendang',    'Cabai Merah',    40 UNION ALL
  SELECT 'Paket Nasi Rendang',    'Bawang Merah',   25 UNION ALL
  SELECT 'Paket Nasi Rendang',    'Bawang Putih',   15 UNION ALL
  SELECT 'Paket Nasi Rendang',    'Gula & Garam',   10 UNION ALL
  SELECT 'Paket Nasi Rendang',    'Kemasan Box',     1 UNION ALL

  -- Nasi Box Telur Balado (yield 1 portion)
  SELECT 'Nasi Box Telur Balado', 'Beras',         150 UNION ALL
  SELECT 'Nasi Box Telur Balado', 'Telur Ayam',      2 UNION ALL
  SELECT 'Nasi Box Telur Balado', 'Minyak Goreng',  25 UNION ALL
  SELECT 'Nasi Box Telur Balado', 'Kemasan Box',     1 UNION ALL

  -- Paket Nasi Uduk (yield 1 portion; uses unpriced Daun Pandan)
  SELECT 'Paket Nasi Uduk',       'Beras',         150 UNION ALL
  SELECT 'Paket Nasi Uduk',       'Santan',         80 UNION ALL
  SELECT 'Paket Nasi Uduk',       'Telur Ayam',      1 UNION ALL
  SELECT 'Paket Nasi Uduk',       'Daun Pandan',     1 UNION ALL
  SELECT 'Paket Nasi Uduk',       'Kemasan Box',     1
) AS v
JOIN recipes r ON r.name = v.recipe_name
JOIN ingredients i ON i.name = v.ingredient_name;

-- 3b. Recipe Items -> Sub-Recipes (multi-level BOM explosion)
INSERT INTO recipe_items (recipe_id, ingredient_id, sub_recipe_id, quantity)
SELECT parent.id, NULL, child.id, v.qty
FROM (
  SELECT 'Ayam Ungkep Kuning' AS parent_name,   'Bumbu Dasar Kuning' AS child_name, 150 AS qty UNION ALL
  SELECT 'Nasi Box Ayam Bakar',   'Ayam Ungkep Kuning',   1 UNION ALL
  SELECT 'Nasi Box Ayam Bakar',   'Sambal Goreng',       30 UNION ALL
  SELECT 'Nasi Box Ayam Kremes',  'Bumbu Dasar Kuning',  25 UNION ALL
  SELECT 'Nasi Box Ayam Kremes',  'Sambal Goreng',       30 UNION ALL
  SELECT 'Nasi Box Telur Balado', 'Sambal Goreng',       40
) AS v
JOIN recipes parent ON parent.name = v.parent_name
JOIN recipes child  ON child.name  = v.child_name;

-- -----------------------------------------------------------------------------
-- 4. Stock Movements (PURCHASE, USAGE, ADJUSTMENT)
--    - Quantities are stored in base_unit ('g', 'ml', 'pcs').
--    - USAGE rows on (CURRENT_DATE - 2 days) match the completed past order for
--      'Ibu Rina (Pengajian)' so /reports/usage displays Sesuai, Lebih, Kurang,
--      and Belum dicatat variances.
--    - Net remaining stock leaves:
--        1) 'Ayam Potong' = 2000 g (low stock -> triggers shopping list deficit)
--        2) 'Kemasan Box' = 0 pcs  (zero stock -> triggers shopping list deficit)
-- -----------------------------------------------------------------------------
INSERT INTO stock_movements (ingredient_id, movement_date, type, quantity, total_cost, production_date, note)
SELECT i.id, v.movement_date, v.type, v.quantity, v.total_cost, v.production_date, v.note
FROM (
  -- Initial purchases (7 days ago)
  SELECT 'Beras' AS ingredient_name,         DATE_SUB(CURDATE(), INTERVAL 7 DAY) AS movement_date, 'PURCHASE' AS type,    50000 AS quantity,  720000 AS total_cost, CAST(NULL AS DATE) AS production_date, 'Stok awal 10 karung' AS note UNION ALL
  SELECT 'Ayam Potong',   DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',     2000,   76000, NULL, 'Stok tipis (2 ekor) - picu daftar belanja' UNION ALL
  SELECT 'Daging Sapi',   DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',    15000, 2025000, NULL, 'Stok awal 15 kg' UNION ALL
  SELECT 'Telur Ayam',    DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',      180,  324000, NULL, 'Stok awal 6 tray' UNION ALL
  SELECT 'Minyak Goreng', DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',    12000,  216000, NULL, 'Stok awal 6 pouch 2 L' UNION ALL
  SELECT 'Santan',        DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',    10000,  280000, NULL, 'Stok awal 10 kotak 1 L' UNION ALL
  SELECT 'Cabai Merah',   DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',    10000,  480000, NULL, 'Stok awal 10 kg' UNION ALL
  SELECT 'Bawang Merah',  DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',    10000,  400000, NULL, 'Stok awal 10 kg' UNION ALL
  SELECT 'Bawang Putih',  DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',     8000,  304000, NULL, 'Stok awal 8 kg' UNION ALL
  SELECT 'Kunyit',        DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',     4000,   72000, NULL, 'Stok awal 4 kg' UNION ALL
  SELECT 'Kecap Manis',   DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',     3600,  132000, NULL, 'Stok awal 6 botol' UNION ALL
  SELECT 'Gula & Garam',  DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',     5000,   90000, NULL, 'Stok awal 5 pack' UNION ALL
  SELECT 'Daun Salam',    DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',      100,   25000, NULL, 'Stok awal 5 ikat' UNION ALL
  SELECT 'Kemasan Box',   DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',       40,   36000, NULL, 'Stok kemasan gelombang pertama' UNION ALL
  SELECT 'Daun Pandan',   DATE_SUB(CURDATE(), INTERVAL 7 DAY), 'PURCHASE',       30,   15000, NULL, 'Stok awal 3 ikat' UNION ALL

  -- Mid-week restock purchase (3 days ago)
  SELECT 'Beras',         DATE_SUB(CURDATE(), INTERVAL 3 DAY), 'PURCHASE',    15000,  216000, NULL, 'Tambahan stok 3 karung' UNION ALL

  -- Actual usage for completed production on (CURRENT_DATE - 2 days):
  -- Planned: Beras 6000, Daging Sapi 3000, Santan 2000, Cabai Merah 1120,
  --          Minyak Goreng 660, Bawang Merah 660, Bawang Putih 380,
  --          Gula & Garam 248, Telur Ayam 40, Kemasan Box 40.
  SELECT 'Beras',         DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',       -6000, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Pemakaian produksi Pengajian Ibu Rina' UNION ALL
  SELECT 'Daging Sapi',   DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',       -3300, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Potongan ekstra rendang (+10%)' UNION ALL
  SELECT 'Santan',        DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',       -2000, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Pemakaian produksi Pengajian Ibu Rina' UNION ALL
  SELECT 'Cabai Merah',   DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',       -1000, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Pemakaian aktual lebih hemat (-10,7%)' UNION ALL
  SELECT 'Minyak Goreng', DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',        -750, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Tambahan minyak penggorengan (+13,6%)' UNION ALL
  SELECT 'Bawang Merah',  DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',        -660, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Pemakaian produksi Pengajian Ibu Rina' UNION ALL
  SELECT 'Gula & Garam',  DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',        -250, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Pemakaian produksi sesuai toleransi' UNION ALL
  SELECT 'Telur Ayam',    DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',         -40, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Pemakaian produksi Pengajian Ibu Rina' UNION ALL
  SELECT 'Kemasan Box',   DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'USAGE',         -40, NULL, DATE_SUB(CURDATE(), INTERVAL 2 DAY), 'Semua kemasan terpakai (sisa 0 pcs)' UNION ALL
  -- ('Bawang Putih' intentionally unrecorded on CURRENT_DATE - 2 days to demo 'Belum dicatat')

  -- Stock adjustment (1 day ago)
  SELECT 'Telur Ayam',    DATE_SUB(CURDATE(), INTERVAL 1 DAY),  'ADJUSTMENT',    -10, NULL, NULL, 'Koreksi stok: 10 butir pecah'
) AS v
JOIN ingredients i ON i.name = v.ingredient_name;

-- -----------------------------------------------------------------------------
-- 5. Orders & Order Items
--    - Past completed order: production_date = CURRENT_DATE - 2 days (for Usage Report)
--    - Order #2: event_date = CURRENT_DATE + 1 day -> locked (H-2 rule)
--    - Orders #3-#5: event_date in +4/+5 days -> editable + production planning
--    - CHECK (production_date <= event_date) satisfied on all rows
-- -----------------------------------------------------------------------------
INSERT INTO orders (customer_name, event_date, production_date) VALUES
  ('Ibu Rina (Pengajian)',    DATE_SUB(CURDATE(), INTERVAL 1 DAY),  DATE_SUB(CURDATE(), INTERVAL 2 DAY)),
  ('Ibu Sari (Rapat Kantor)', DATE_ADD(CURDATE(), INTERVAL 1 DAY),  CURDATE()),
  ('Pak Budi (Syukuran)',     DATE_ADD(CURDATE(), INTERVAL 4 DAY), DATE_ADD(CURDATE(), INTERVAL 4 DAY)),
  ('Klinik Sehat (Seminar)',  DATE_ADD(CURDATE(), INTERVAL 5 DAY), DATE_ADD(CURDATE(), INTERVAL 4 DAY)),
  ('Keluarga Wijaya',         DATE_ADD(CURDATE(), INTERVAL 5 DAY), DATE_ADD(CURDATE(), INTERVAL 5 DAY));

INSERT INTO order_items (order_id, menu_id, portions)
SELECT o.id, r.id, v.portions
FROM (
  SELECT 'Ibu Rina (Pengajian)' AS customer_name,    'Paket Nasi Rendang' AS menu_name,    20 AS portions UNION ALL
  SELECT 'Ibu Rina (Pengajian)',    'Nasi Box Telur Balado', 20 UNION ALL
  SELECT 'Ibu Sari (Rapat Kantor)', 'Nasi Box Ayam Bakar',   30 UNION ALL
  SELECT 'Ibu Sari (Rapat Kantor)', 'Nasi Box Telur Balado', 20 UNION ALL
  SELECT 'Pak Budi (Syukuran)',     'Nasi Box Ayam Bakar',   50 UNION ALL
  SELECT 'Pak Budi (Syukuran)',     'Paket Nasi Rendang',    30 UNION ALL
  SELECT 'Klinik Sehat (Seminar)',  'Nasi Box Ayam Kremes',  40 UNION ALL
  SELECT 'Keluarga Wijaya',         'Paket Nasi Rendang',    40 UNION ALL
  SELECT 'Keluarga Wijaya',         'Nasi Box Telur Balado', 25
) AS v
JOIN orders o ON o.customer_name = v.customer_name
JOIN recipes r ON r.name = v.menu_name;
