BEGIN;

INSERT INTO products (sku, name, price, stock, is_active, created_at) VALUES
    ('SKU-001', 'Lakban Bening 48mm x 90m', 15000, 120, TRUE, now() - interval '14 days'),
    ('SKU-002', 'Kardus Packing 30x20x20 cm', 8500, 85, TRUE, now() - interval '13 days'),
    ('SKU-003', 'Bubble Wrap 125cm x 50m', 145000, 8, TRUE, now() - interval '12 days'),
    ('SKU-004', 'Plastik Polymailer 25x35 cm (100 pcs)', 32000, 45, TRUE, now() - interval '11 days'),
    ('SKU-005', 'Label Thermal 100x150mm (500 pcs)', 48000, 6, TRUE, now() - interval '10 days'),
    ('SKU-006', 'Sarung Tangan Safety Katun (Lusin)', 42000, 30, TRUE, now() - interval '9 days'),
    ('SKU-007', 'Stretch Film 50cm x 200m', 95000, 18, TRUE, now() - interval '8 days'),
    ('SKU-008', 'Palet Plastik Heavy Duty 120x100cm', 385000, 4, TRUE, now() - interval '7 days'),
    ('SKU-009', 'Cutter Heavy Duty 18mm', 22000, 55, TRUE, now() - interval '6 days'),
    ('SKU-010', 'Refill Mata Pisau Cutter (10 pcs)', 12000, 10, TRUE, now() - interval '5 days'),
    ('SKU-011', 'Tali Strapping Band 15mm (Roll)', 175000, 14, TRUE, now() - interval '4 days'),
    ('SKU-012', 'Klem Seng Strapping (1000 pcs)', 65000, 0, FALSE, now() - interval '3 days'),
    ('SKU-013', 'Timbangan Digital Gudang 150kg', 850000, 3, TRUE, now() - interval '2 days'),
    ('SKU-014', 'Spidol Permanen Hitam (Box 12 pcs)', 78000, 25, TRUE, now() - interval '1 day');

-- Produk SKU-012, SKU-013, dan SKU-014 sengaja belum memiliki stock_movements
-- agar skenario DELETE 204 (tanpa riwayat) vs 409 PRODUCT_HAS_HISTORY dapat diuji.
INSERT INTO stock_movements (product_id, type, qty, note, created_at)
SELECT id, 'in', 130, 'Stok awal gudang utama', now() - interval '10 days' FROM products WHERE sku = 'SKU-001'
UNION ALL
SELECT id, 'out', 10, 'Sales order #1', now() - interval '2 hours' FROM products WHERE sku = 'SKU-001'
UNION ALL
SELECT id, 'in', 90, 'Restock supplier kardus', now() - interval '9 days' FROM products WHERE sku = 'SKU-002'
UNION ALL
SELECT id, 'out', 5, 'Sales order #1', now() - interval '2 hours' FROM products WHERE sku = 'SKU-002'
UNION ALL
SELECT id, 'in', 12, 'Stok awal bubble wrap', now() - interval '8 days' FROM products WHERE sku = 'SKU-003'
UNION ALL
SELECT id, 'out', 4, 'Pengiriman cabang Surabaya', now() - interval '1 day' FROM products WHERE sku = 'SKU-003'
UNION ALL
SELECT id, 'in', 45, 'Stok awal polymailer', now() - interval '7 days' FROM products WHERE sku = 'SKU-004'
UNION ALL
SELECT id, 'in', 10, 'Stok awal label thermal', now() - interval '6 days' FROM products WHERE sku = 'SKU-005'
UNION ALL
SELECT id, 'out', 4, 'Pemakaian operasional packing', now() - interval '5 hours' FROM products WHERE sku = 'SKU-005'
UNION ALL
SELECT id, 'in', 30, 'Stok awal sarung tangan', now() - interval '5 days' FROM products WHERE sku = 'SKU-006'
UNION ALL
SELECT id, 'in', 18, 'Stok awal stretch film', now() - interval '5 days' FROM products WHERE sku = 'SKU-007'
UNION ALL
SELECT id, 'in', 4, 'Stok awal palet plastik', now() - interval '4 days' FROM products WHERE sku = 'SKU-008'
UNION ALL
SELECT id, 'in', 55, 'Stok awal cutter', now() - interval '4 days' FROM products WHERE sku = 'SKU-009'
UNION ALL
SELECT id, 'in', 10, 'Stok awal refill pisau', now() - interval '3 days' FROM products WHERE sku = 'SKU-010'
UNION ALL
SELECT id, 'in', 14, 'Stok awal strapping band', now() - interval '3 days' FROM products WHERE sku = 'SKU-011';

-- Sample sales orders
INSERT INTO sales_orders (customer, status, total, created_at)
VALUES
    ('PT Nusantara Logistik', 'CREATED', 192500, now() - interval '2 hours'),
    ('CV Sentosa Abadi', 'CANCELLED', 145000, now() - interval '1 day');

UPDATE sales_orders
SET cancelled_at = now() - interval '20 hours'
WHERE customer = 'CV Sentosa Abadi';

INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
SELECT o.id, 'SKU-001', 10, 15000 FROM sales_orders o WHERE o.customer = 'PT Nusantara Logistik'
UNION ALL
SELECT o.id, 'SKU-002', 5, 8500 FROM sales_orders o WHERE o.customer = 'PT Nusantara Logistik'
UNION ALL
SELECT o.id, 'SKU-003', 1, 145000 FROM sales_orders o WHERE o.customer = 'CV Sentosa Abadi';

COMMIT;
