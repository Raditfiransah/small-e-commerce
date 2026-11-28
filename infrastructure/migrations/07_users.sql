\connect user_db

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         varchar NOT NULL UNIQUE,
    name          varchar NOT NULL,
    password_hash text NOT NULL,
    role          varchar NOT NULL DEFAULT 'CUSTOMER' CHECK (role IN ('CUSTOMER', 'ADMIN', 'SUPER_ADMIN')),
    created_at    timestamptz NOT NULL DEFAULT now()
);
