BEGIN;

INSERT INTO products (sku, name, price, stock, is_active, created_at) VALUES
    ('SKU-001', 'Clear Packing Tape 48mm x 90m', 15000, 120, TRUE, now() - interval '14 days'),
    ('SKU-002', 'Corrugated Shipping Box 30x20x20 cm', 8500, 85, TRUE, now() - interval '13 days'),
    ('SKU-003', 'Bubble Wrap Roll 125cm x 50m', 145000, 8, TRUE, now() - interval '12 days'),
    ('SKU-004', 'Polymailer Shipping Bags 25x35 cm (100 pcs)', 32000, 45, TRUE, now() - interval '11 days'),
    ('SKU-005', 'Thermal Shipping Labels 100x150mm (500 pcs)', 48000, 6, TRUE, now() - interval '10 days'),
    ('SKU-006', 'Cotton Safety Work Gloves (Dozen)', 42000, 30, TRUE, now() - interval '9 days'),
    ('SKU-007', 'Pallet Stretch Film 50cm x 200m', 95000, 18, TRUE, now() - interval '8 days'),
    ('SKU-008', 'Heavy Duty Plastic Pallet 120x100cm', 385000, 4, TRUE, now() - interval '7 days'),
    ('SKU-009', 'Heavy Duty Utility Knife 18mm', 22000, 55, TRUE, now() - interval '6 days'),
    ('SKU-010', 'Utility Knife Replacement Blades (10 pcs)', 12000, 10, TRUE, now() - interval '5 days'),
    ('SKU-011', 'PP Strapping Band 15mm (Roll)', 175000, 14, TRUE, now() - interval '4 days'),
    ('SKU-012', 'Metal Strapping Seals (1000 pcs)', 65000, 0, FALSE, now() - interval '3 days'),
    ('SKU-013', 'Digital Warehouse Scale 150kg', 850000, 3, TRUE, now() - interval '2 days'),
    ('SKU-014', 'Permanent Black Markers (Box of 12)', 78000, 25, TRUE, now() - interval '1 day');

-- SKU-012, SKU-013, and SKU-014 intentionally have no stock_movements
-- so DELETE 204 (no history) vs 409 PRODUCT_HAS_HISTORY can be tested.
INSERT INTO stock_movements (product_id, type, qty, note, created_at)
SELECT id, 'in', 130, 'Initial main warehouse stock', now() - interval '10 days' FROM products WHERE sku = 'SKU-001'
UNION ALL
SELECT id, 'out', 10, 'Sales order #1', now() - interval '2 hours' FROM products WHERE sku = 'SKU-001'
UNION ALL
SELECT id, 'in', 90, 'Supplier box restock', now() - interval '9 days' FROM products WHERE sku = 'SKU-002'
UNION ALL
SELECT id, 'out', 5, 'Sales order #1', now() - interval '2 hours' FROM products WHERE sku = 'SKU-002'
UNION ALL
SELECT id, 'in', 12, 'Initial bubble wrap stock', now() - interval '8 days' FROM products WHERE sku = 'SKU-003'
UNION ALL
SELECT id, 'out', 4, 'Dispatch to Surabaya branch', now() - interval '1 day' FROM products WHERE sku = 'SKU-003'
UNION ALL
SELECT id, 'in', 45, 'Initial polymailer stock', now() - interval '7 days' FROM products WHERE sku = 'SKU-004'
UNION ALL
SELECT id, 'in', 10, 'Initial thermal label stock', now() - interval '6 days' FROM products WHERE sku = 'SKU-005'
UNION ALL
SELECT id, 'out', 4, 'Packing station usage', now() - interval '5 hours' FROM products WHERE sku = 'SKU-005'
UNION ALL
SELECT id, 'in', 30, 'Initial safety gloves stock', now() - interval '5 days' FROM products WHERE sku = 'SKU-006'
UNION ALL
SELECT id, 'in', 18, 'Initial stretch film stock', now() - interval '5 days' FROM products WHERE sku = 'SKU-007'
UNION ALL
SELECT id, 'in', 4, 'Initial plastic pallet stock', now() - interval '4 days' FROM products WHERE sku = 'SKU-008'
UNION ALL
SELECT id, 'in', 55, 'Initial utility knife stock', now() - interval '4 days' FROM products WHERE sku = 'SKU-009'
UNION ALL
SELECT id, 'in', 10, 'Initial replacement blades stock', now() - interval '3 days' FROM products WHERE sku = 'SKU-010'
UNION ALL
SELECT id, 'in', 14, 'Initial strapping band stock', now() - interval '3 days' FROM products WHERE sku = 'SKU-011';

-- Sample sales orders
INSERT INTO sales_orders (customer, status, total, created_at)
VALUES
    ('Nusantara Logistics Ltd.', 'CREATED', 192500, now() - interval '2 hours'),
    ('Sentosa Trading Co.', 'CANCELLED', 145000, now() - interval '1 day');

UPDATE sales_orders
SET cancelled_at = now() - interval '20 hours'
WHERE customer = 'Sentosa Trading Co.';

INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
SELECT o.id, 'SKU-001', 10, 15000 FROM sales_orders o WHERE o.customer = 'Nusantara Logistics Ltd.'
UNION ALL
SELECT o.id, 'SKU-002', 5, 8500 FROM sales_orders o WHERE o.customer = 'Nusantara Logistics Ltd.'
UNION ALL
SELECT o.id, 'SKU-003', 1, 145000 FROM sales_orders o WHERE o.customer = 'Sentosa Trading Co.';

COMMIT;
