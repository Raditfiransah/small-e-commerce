\connect inventory_db

CREATE TABLE products (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name           varchar NOT NULL,
    price          decimal NOT NULL CHECK (price >= 0),
    stock_quantity int NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE product_variants (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id     uuid NOT NULL,
    sku            varchar NOT NULL UNIQUE,
    size           varchar NOT NULL CHECK (size IN ('XS', 'S', 'M', 'L', 'XL', 'XXL')),
    color          varchar NOT NULL,
    stock_quantity int NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_variants_product_id_idx ON product_variants (product_id);

CREATE TABLE processed_events (
    event_id     uuid PRIMARY KEY,
    event_type   varchar NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now()
);

\connect notification_db

CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id   uuid NOT NULL,
    event_type varchar NOT NULL,
    message    text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX notifications_order_id_idx ON notifications (order_id);

CREATE TABLE processed_events (
    event_id     uuid PRIMARY KEY,
    event_type   varchar NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now()
);
