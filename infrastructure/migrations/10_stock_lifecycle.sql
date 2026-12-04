\connect order_db

ALTER TABLE orders ADD COLUMN IF NOT EXISTS expires_at timestamptz;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS cancelled_at timestamptz;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS cancel_reason text NOT NULL DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS restock_on_refund boolean NOT NULL DEFAULT false;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS return_received_at timestamptz;

UPDATE orders SET expires_at = created_at + interval '30 minutes' WHERE expires_at IS NULL;
ALTER TABLE orders ALTER COLUMN expires_at SET DEFAULT (now() + interval '30 minutes');
ALTER TABLE orders ALTER COLUMN expires_at SET NOT NULL;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;
ALTER TABLE orders ADD CONSTRAINT orders_status_check
    CHECK (status IN ('PENDING', 'STOCK_RESERVED', 'COMPLETED', 'FAILED',
                      'REFUND_REQUESTED', 'REFUNDED', 'CANCELLED', 'EXPIRED'));

CREATE INDEX IF NOT EXISTS orders_expiry_idx
    ON orders (expires_at) WHERE status IN ('PENDING', 'STOCK_RESERVED');

\connect inventory_db

ALTER TABLE products ADD COLUMN IF NOT EXISTS unallocated_stock int NOT NULL DEFAULT 0;
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_unallocated_stock_check;
ALTER TABLE products ADD CONSTRAINT products_unallocated_stock_check CHECK (unallocated_stock >= 0);

ALTER TABLE product_variants ALTER COLUMN price DROP NOT NULL;
UPDATE product_variants SET price = NULL WHERE price = 0;
ALTER TABLE product_variants ADD COLUMN IF NOT EXISTS archived_at timestamptz;

UPDATE products p
SET unallocated_stock = p.stock_quantity, stock_quantity = 0
WHERE p.stock_quantity > 0
  AND EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id = p.id);

CREATE TABLE IF NOT EXISTS order_reservations (
    order_id    uuid PRIMARY KEY,
    status      varchar NOT NULL CHECK (status IN ('RESERVED', 'RELEASED')),
    items       jsonb NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    released_at timestamptz
);

\connect catalog_db

ALTER TABLE product_variants ADD COLUMN IF NOT EXISTS archived_at timestamptz;

\connect payment_db

ALTER TABLE payments ADD COLUMN IF NOT EXISTS restock_items boolean NOT NULL DEFAULT false;
