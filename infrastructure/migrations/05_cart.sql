CREATE DATABASE cart_db;

\connect cart_db

CREATE TABLE carts (
    customer_id uuid PRIMARY KEY,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE cart_items (
    customer_id uuid NOT NULL REFERENCES carts (customer_id) ON DELETE CASCADE,
    product_id  uuid NOT NULL,
    quantity    int NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (customer_id, product_id)
);
