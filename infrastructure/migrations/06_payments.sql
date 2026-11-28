CREATE DATABASE payment_db;

\connect payment_db

CREATE TABLE payments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        uuid NOT NULL UNIQUE,
    customer_id     uuid NOT NULL,
    amount          decimal NOT NULL CHECK (amount > 0),
    currency        varchar(3) NOT NULL DEFAULT 'USD',
    status          varchar NOT NULL CHECK (status IN ('PAID', 'REFUNDED')),
    idempotency_key varchar NOT NULL UNIQUE,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
