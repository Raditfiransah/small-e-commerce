\connect order_db

CREATE TABLE orders (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id  uuid NOT NULL,
    status       varchar NOT NULL DEFAULT 'PENDING',
    total_amount decimal NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id   uuid NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id uuid NOT NULL,
    variant_id uuid,
    quantity   int NOT NULL CHECK (quantity > 0),
    unit_price decimal NOT NULL CHECK (unit_price >= 0)
);

CREATE INDEX order_items_order_id_idx ON order_items (order_id);

CREATE TABLE processed_events (
    event_id     uuid PRIMARY KEY,
    event_type   varchar NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now()
);
