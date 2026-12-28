-- Demo data. Stock is never typed in by hand: it is computed from the movements
-- at the end, so stock and history agree by construction.

INSERT INTO products (sku, name, price, is_active, created_at) VALUES
    ('BRS-RAJ-05',  'Beras Rajawali Premium 5 kg',       78500, TRUE,  now() - interval '60 days'),
    ('MYK-SAN-02',  'Minyak Goreng Sania 2 L',           38900, TRUE,  now() - interval '60 days'),
    ('GLA-GLK-01',  'Gula Pasir Gulaku 1 kg',            18500, TRUE,  now() - interval '60 days'),
    ('TPG-SGB-01',  'Tepung Terigu Segitiga Biru 1 kg',  13200, TRUE,  now() - interval '55 days'),
    ('KPI-KPA-165', 'Kopi Kapal Api Special 165 g',      17800, TRUE,  now() - interval '55 days'),
    ('TEH-SRW-25',  'Teh Celup Sariwangi isi 25',         7900, TRUE,  now() - interval '50 days'),
    ('MIE-IDG-40',  'Indomie Goreng 1 dus isi 40',      118000, TRUE,  now() - interval '50 days'),
    ('SUS-UHT-1L',  'Susu UHT Full Cream 1 L',           19900, TRUE,  now() - interval '45 days'),
    ('AIR-AQU-600', 'Aqua 600 ml 1 dus isi 24',          52000, TRUE,  now() - interval '45 days'),
    ('KCP-BNG-520', 'Kecap Manis Bango 520 ml',          24700, TRUE,  now() - interval '40 days'),
    ('SBN-LFB-450', 'Sabun Cair Lifebuoy 450 ml',        26500, TRUE,  now() - interval '40 days'),
    ('DTR-RNS-770', 'Deterjen Rinso 770 g',              23400, TRUE,  now() - interval '35 days'),
    ('TSU-PSO-250', 'Tisu Wajah Paseo 250 lembar',       14600, TRUE,  now() - interval '30 days'),
    ('LMP-PHL-12W', 'Lampu LED Philips 12 W',            45900, FALSE, now() - interval '90 days'),
    ('BTR-ABC-AA4', 'Baterai ABC Alkaline AA isi 4',     21500, FALSE, now() - interval '90 days'),
    -- No movements on purpose: last_movement_at is null and it can be deleted.
    ('GAL-LMN-19',  'Galon Le Minerale 15 L',            22000, TRUE,  now() - interval '1 day');

INSERT INTO stock_movements (product_id, type, qty, note, created_at)
SELECT p.id, m.type, m.qty, m.note, now() - m.age
FROM (VALUES
    ('BRS-RAJ-05',  'in',  120, 'Initial stock',             interval '59 days'),
    ('BRS-RAJ-05',  'out',   3, 'Damaged packaging',         interval '12 days'),
    ('MYK-SAN-02',  'in',   90, 'Initial stock',             interval '59 days'),
    ('GLA-GLK-01',  'in',  150, 'Initial stock',             interval '59 days'),
    ('TPG-SGB-01',  'in',   80, 'Initial stock',             interval '54 days'),
    ('KPI-KPA-165', 'in',   60, 'Initial stock',             interval '54 days'),
    ('KPI-KPA-165', 'out',  52, 'Transfer to Bekasi branch', interval '3 days'),
    ('TEH-SRW-25',  'in',  200, 'Initial stock',             interval '49 days'),
    ('MIE-IDG-40',  'in',   45, 'Initial stock',             interval '49 days'),
    ('SUS-UHT-1L',  'in',   36, 'Initial stock',             interval '44 days'),
    ('SUS-UHT-1L',  'out',  36, 'Expired, written off',      interval '5 hours'),
    ('AIR-AQU-600', 'in',   70, 'Initial stock',             interval '44 days'),
    ('KCP-BNG-520', 'in',   10, 'Initial stock',             interval '39 days'),
    ('SBN-LFB-450', 'in',   48, 'Initial stock',             interval '39 days'),
    ('DTR-RNS-770', 'in',   64, 'Initial stock',             interval '34 days'),
    ('TSU-PSO-250', 'in',    5, 'Initial stock',             interval '29 days'),
    ('LMP-PHL-12W', 'in',   14, 'Initial stock',             interval '89 days'),
    ('BTR-ABC-AA4', 'in',    4, 'Initial stock',             interval '89 days')
) AS m (sku, type, qty, note, age)
JOIN products p USING (sku);

INSERT INTO sales_orders (customer, status, total, created_at, cancelled_at) VALUES
    ('Toko Sumber Rejeki', 'CREATED',   0, now() - interval '2 days',  NULL),
    ('Warung Bu Tini',     'CANCELLED', 0, now() - interval '1 day',   now() - interval '20 hours'),
    ('Kantin Sejahtera',   'CREATED',   0, now() - interval '2 hours', NULL);

INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
SELECT o.id, i.sku, i.qty, p.price
FROM (VALUES
    ('Toko Sumber Rejeki', 'BRS-RAJ-05', 10),
    ('Toko Sumber Rejeki', 'MYK-SAN-02', 12),
    ('Toko Sumber Rejeki', 'GLA-GLK-01', 20),
    ('Warung Bu Tini',     'MIE-IDG-40',  5),
    ('Warung Bu Tini',     'TEH-SRW-25', 10),
    ('Kantin Sejahtera',   'MIE-IDG-40',  3),
    ('Kantin Sejahtera',   'AIR-AQU-600', 6)
) AS i (customer, sku, qty)
JOIN sales_orders o USING (customer)
JOIN products p USING (sku);

UPDATE sales_orders o
SET total = (SELECT sum(i.qty::bigint * i.unit_price) FROM sales_order_items i WHERE i.order_id = o.id);

-- Every order takes stock out; a cancelled one also puts it back.
INSERT INTO stock_movements (product_id, type, qty, note, order_id, created_at)
SELECT p.id, 'out', i.qty, 'Order #' || o.id, o.id, o.created_at
FROM sales_order_items i
JOIN sales_orders o ON o.id = i.order_id
JOIN products p USING (sku);

INSERT INTO stock_movements (product_id, type, qty, note, order_id, created_at)
SELECT p.id, 'in', i.qty, 'Order #' || o.id || ' cancelled', o.id, o.cancelled_at
FROM sales_order_items i
JOIN sales_orders o ON o.id = i.order_id AND o.status = 'CANCELLED'
JOIN products p USING (sku);

UPDATE products p
SET stock = m.balance
FROM (
    SELECT product_id, sum(CASE type WHEN 'in' THEN qty ELSE -qty END) AS balance
    FROM stock_movements
    GROUP BY product_id
) m
WHERE m.product_id = p.id;
