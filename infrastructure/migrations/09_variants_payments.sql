\connect order_db

ALTER TABLE orders ADD COLUMN IF NOT EXISTS subtotal_amount decimal NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS shipping_amount decimal NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS currency varchar(3) NOT NULL DEFAULT 'IDR';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS refund_reason text NOT NULL DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS refund_requested_at timestamptz;

UPDATE orders SET subtotal_amount = total_amount WHERE subtotal_amount = 0;
UPDATE orders SET status = 'STOCK_RESERVED' WHERE status = 'PROCESSING';
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;
ALTER TABLE orders ADD CONSTRAINT orders_status_check
    CHECK (status IN ('PENDING', 'STOCK_RESERVED', 'COMPLETED', 'FAILED', 'REFUND_REQUESTED', 'REFUNDED'));

\connect inventory_db

ALTER TABLE products ADD COLUMN IF NOT EXISTS catalog_product_id uuid;
CREATE UNIQUE INDEX IF NOT EXISTS products_catalog_product_id_key
    ON products (catalog_product_id) WHERE catalog_product_id IS NOT NULL;

ALTER TABLE product_variants ADD COLUMN IF NOT EXISTS catalog_variant_id uuid;
ALTER TABLE product_variants ADD COLUMN IF NOT EXISTS price decimal NOT NULL DEFAULT 0;
UPDATE product_variants v SET price = p.price FROM products p WHERE v.product_id = p.id AND v.price = 0;
CREATE UNIQUE INDEX IF NOT EXISTS product_variants_catalog_variant_id_key
    ON product_variants (catalog_variant_id) WHERE catalog_variant_id IS NOT NULL;

\connect cart_db

ALTER TABLE cart_items ADD COLUMN IF NOT EXISTS id uuid DEFAULT gen_random_uuid();
UPDATE cart_items SET id = gen_random_uuid() WHERE id IS NULL;
ALTER TABLE cart_items ALTER COLUMN id SET NOT NULL;
ALTER TABLE cart_items DROP CONSTRAINT IF EXISTS cart_items_pkey;
ALTER TABLE cart_items ADD PRIMARY KEY (id);
ALTER TABLE cart_items ADD COLUMN IF NOT EXISTS variant_id uuid;
CREATE UNIQUE INDEX IF NOT EXISTS cart_items_line_key
    ON cart_items (customer_id, product_id, COALESCE(variant_id, '00000000-0000-0000-0000-000000000000'::uuid));

\connect payment_db

ALTER TABLE payments ALTER COLUMN currency SET DEFAULT 'IDR';
UPDATE payments SET currency = 'IDR' WHERE currency = 'USD';
