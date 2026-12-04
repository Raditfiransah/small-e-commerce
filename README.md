# OrderFlow

Distributed order processing backend: 6 Go services, PostgreSQL, RabbitMQ. Design and contracts live in [ARCHITECTURE.MD](ARCHITECTURE.MD).

## Run

```bash
cp .env.example .env
docker compose up --build
```

Migrations only run on an empty volume, so after a schema change start with `docker compose down -v`.

| Service | URL |
|---|---|
| Order | http://localhost:8080/api/v1/orders |
| Inventory | http://localhost:8080/api/v1/products |
| Notification | http://localhost:8080/api/v1/notifications |
| Catalog | http://localhost:8080/api/v1/catalog/products |
| Cart | http://localhost:8080/api/v1/carts |
| Payment | http://localhost:8080/api/v1/payments |
| Auth | http://localhost:8080/api/v1/auth |
| Users | http://localhost:8080/api/v1/users |
| API Gateway | http://localhost:8080 |
| RabbitMQ management | http://localhost:15672 (guest/guest) |

## Smoke test

```bash
# add a product with stock
curl -sX POST localhost:8080/api/v1/products \
  -H 'Content-Type: application/json' \
   -d '{"name":"Oversized Tee","price":29.9,"variants":[{"sku":"TEE-BLK-M","size":"M","color":"Black"}]}'

# create an order for it
curl -sX POST localhost:8080/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"customer_id":"11111111-1111-1111-1111-111111111111",
        "items":[{"product_id":"<product id>","variant_id":"<variant id>","quantity":2}]}'

# status should move PENDING -> STOCK_RESERVED, then COMPLETED after payment
curl -s localhost:8080/api/v1/orders/<order id>/status
curl -s localhost:8080/api/v1/products
curl -s localhost:8080/api/v1/notifications
```

Order more than the stock and the order ends `FAILED`. Payment is accepted only while the order is
`STOCK_RESERVED`; successful payment moves the order to `COMPLETED`. A refund is allowed only after
the customer creates a refund request and the order becomes `REFUND_REQUESTED`.

The same flow is scripted in `scripts/integration-test.sh`; it needs the stack running and `jq`.

## CI

| Workflow | Does |
|---|---|
| `lint.yml` | gofmt, `go vet`, staticcheck |
| `test.yml` | `go test -race -cover`, `go build` |
| `integration.yml` | `docker compose up`, runs the order → inventory → Postgres flow |
| `docker.yml` | builds the three service images |
| `security.yml` | govulncheck, gosec, trivy (dependencies and secrets) |

## Local development (without Docker)

Migrations assume three databases on one PostgreSQL instance and are applied in order:

```bash
psql -U postgres -f infrastructure/migrations/01_databases.sql
psql -U postgres -f infrastructure/migrations/02_orders.sql
psql -U postgres -f infrastructure/migrations/03_inventory_notification.sql
psql -U postgres -f infrastructure/migrations/04_catalog.sql
psql -U postgres -f infrastructure/migrations/05_cart.sql
psql -U postgres -f infrastructure/migrations/06_payments.sql
psql -U postgres -f infrastructure/migrations/07_users.sql
psql -U postgres -f infrastructure/migrations/08_auth.sql
psql -U postgres -f infrastructure/migrations/09_variants_payments.sql
```

Then run a service from its own directory, for example:

```bash
cd services/order-service
DATABASE_URL='postgres://orderflow:orderflow@localhost:5432/order_db?sslmode=disable' \
RABBITMQ_URL='amqp://guest:guest@localhost:5672/' \
ORDER_INVENTORY_INTERNAL_TOKEN='replace-with-order-inventory-random-token' \
PAYMENT_ORDER_INTERNAL_TOKEN='replace-with-payment-order-random-token' \
go run ./cmd
```

All API routes are available through Traefik at `http://localhost:8080`.
Set `JWT_SECRET`, `AUTH_USER_INTERNAL_TOKEN`, `ORDER_INVENTORY_INTERNAL_TOKEN`, and
`PAYMENT_ORDER_INTERNAL_TOKEN` in `.env` to random values of at least 32 characters before
starting Compose.
All business endpoints require `Authorization: Bearer <access_token>`. Health checks,
registration, login, and refresh remain public.
Internal routes (`/internal/*`) require `X-Internal-Token` and are not routed by Traefik.
`auth-service` and `user-service` must share `AUTH_USER_INTERNAL_TOKEN`; `order-service`
and `inventory-service` must share `ORDER_INVENTORY_INTERNAL_TOKEN`; `order-service` and
`payment-service` must share `PAYMENT_ORDER_INTERNAL_TOKEN`.
Auth requires `JWT_SECRET` and uses `CUSTOMER`, `ADMIN`, and `SUPER_ADMIN` roles.
Catalog routes use `/api/v1/catalog/products` at the gateway and are rewritten
to the catalog service's `/api/v1/products` endpoint.

`DATABASE_URL` and `RABBITMQ_URL` are required by every service; `PORT` defaults to 8001/8002/8003.
Order Service also needs `INVENTORY_URL` (default `http://localhost:8002`) and reads the product or
variant price from Inventory, so `unit_price` is never taken from the client. Payment Service needs
`ORDER_URL` (default `http://localhost:8001`) to validate the order before accepting a payment or refund.

## Storefront

The SvelteKit storefront lives in `frontend/` and talks to the gateway directly. Start the backend first,
then run:

```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

Set `VITE_API_URL` when the gateway is not at `http://localhost:8080/api/v1`. The storefront uses real
catalog, auth, cart, order, payment, inventory, and role-gated notification APIs; empty service responses
are rendered as empty states.
