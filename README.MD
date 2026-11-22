# OrderFlow

Distributed order processing backend: 3 Go services, PostgreSQL, RabbitMQ. Design and contracts live in [ARCHITECTURE.MD](ARCHITECTURE.MD).

## Run

```bash
cp .env.example .env
docker compose up --build
```

Migrations only run on an empty volume, so after a schema change start with `docker compose down -v`.

| Service | URL |
|---|---|
| Order | http://localhost:8001 |
| Inventory | http://localhost:8002 |
| Notification | http://localhost:8003 |
| RabbitMQ management | http://localhost:15672 (guest/guest) |

## Smoke test

```bash
# add a product with stock
curl -sX POST localhost:8002/api/v1/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Keyboard","price":49.9,"stock_quantity":10}'

# create an order for it
curl -sX POST localhost:8001/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"customer_id":"11111111-1111-1111-1111-111111111111",
       "items":[{"product_id":"<product id>","quantity":2}]}'

# status should move PENDING -> COMPLETED, stock drops to 8
curl -s localhost:8001/api/v1/orders/<order id>/status
curl -s localhost:8002/api/v1/products
curl -s localhost:8003/api/v1/notifications
```

Order more than the stock and the order ends `FAILED`.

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
psql -U postgres -f migrations/01_databases.sql
psql -U postgres -f migrations/02_orders.sql
psql -U postgres -f migrations/03_inventory_notification.sql
```

Then run a service from its own directory, for example:

```bash
cd order-service
DATABASE_URL='postgres://orderflow:orderflow@localhost:5432/order_db?sslmode=disable' \
RABBITMQ_URL='amqp://guest:guest@localhost:5672/' \
go run ./cmd
```

`DATABASE_URL` and `RABBITMQ_URL` are required by every service; `PORT` defaults to 8001/8002/8003.
Order Service also needs `INVENTORY_URL` (default `http://localhost:8002`); it reads the product price
from Inventory, so `unit_price` is never taken from the client.
