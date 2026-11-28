CREATE DATABASE catalog_db;

\connect catalog_db

CREATE TABLE products (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        varchar NOT NULL,
    description text NOT NULL DEFAULT '',
    material    varchar NOT NULL DEFAULT '',
    brand       varchar NOT NULL DEFAULT '',
    categories  text[] NOT NULL DEFAULT '{}',
    collections text[] NOT NULL DEFAULT '{}',
    tags        text[] NOT NULL DEFAULT '{}',
    images      text[] NOT NULL DEFAULT '{}',
    price       decimal NOT NULL CHECK (price > 0),
    created_at  timestamptz NOT NULL DEFAULT now()
);


CREATE TABLE product_variants (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    sku        varchar NOT NULL UNIQUE,
    size       varchar NOT NULL CHECK (size IN ('XS', 'S', 'M', 'L', 'XL', 'XXL')),
    color      varchar NOT NULL,
    price      decimal NOT NULL CHECK (price > 0),
    images     text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_variants_product_id_idx ON product_variants (product_id);
