# OrderFlow — Architecture

Distributed order processing backend: 6 Go services, PostgreSQL, RabbitMQ, Docker Compose. Learning distributed systems, not infra orchestration — no Kubernetes, no Kafka.

## Services

| Service | Owns | Port |
|---|---|---|
| Order Service | orders, order_items | 8001 |
| Inventory Service | products | 8002 |
| Notification Service | notifications | 8003 |
| Catalog Service | product metadata | 8004 |
| Cart Service | customer carts | 8005 |
| Payment Service | payment records | 8006 |
| User Service | users and roles | 8007 |
| Auth Service | login and tokens | 8008 |

Each service has its own database. Services talk only through RabbitMQ events — never each other's DB.

## Order flow

1. `POST /orders` → Order Service saves order as `PENDING`, publishes `order.created`, returns `201`.
2. Inventory Service consumes `order.created`, checks and reserves stock in one transaction.
3. Inventory publishes `inventory.reserved` or `inventory.rejected`.
4. Order Service consumes the result and sets status `COMPLETED` or `FAILED`.
5. Order Service publishes `order.status_updated`.
6. Notification Service consumes it and stores a notification.

Status lifecycle: `PENDING` → `PROCESSING` → `COMPLETED` | `FAILED`.
`COMPLETED` = stock reserved (no payment/delivery in scope).

## Event contracts

Envelope for every event:

```json
{
  "event_id": "uuid",
  "event_type": "order.created",
  "timestamp": "2026-11-21T12:00:00Z",
  "payload": { }
}
```

| event_type | Producer → Consumer | payload |
|---|---|---|
| `order.created` | Order → Inventory | `{order_id, items: [{product_id, quantity}]}` |
| `inventory.reserved` | Inventory → Order | `{order_id, success: true}` |
| `inventory.rejected` | Inventory → Order | `{order_id, success: false, reason: "INSUFFICIENT_STOCK"}` |
| `order.status_updated` | Order → Notification | `{order_id, status}` |

Contracts live in `contracts/events/` as Go structs. Shared shapes only — no shared DB models or business logic.

## Database schemas

**orders**: `id uuid PK`, `customer_id uuid`, `status varchar`, `total_amount decimal`, `created_at`, `updated_at`
**order_items**: `id uuid PK`, `order_id uuid`, `product_id uuid`, `quantity int`, `unit_price decimal`
**catalog products**: `id uuid PK`, `name`, `description`, `material`, `brand`, `categories[]`, `collections[]`, `tags[]`, `images[]`, `price`, `created_at`
**product_variants**: `id uuid PK`, `product_id uuid`, `sku unique`, `size XS–XXL`, `color`, `price`, `images[]`, `created_at`
**inventory product_variants**: `id uuid PK`, `product_id uuid`, `sku unique`, `size`, `color`, `stock_quantity`, `created_at`
**notifications**: `id uuid PK`, `order_id uuid`, `event_type varchar`, `message text`, `created_at`

Add `processed_events (event_id PK)` to Inventory and Notification to make consumption idempotent.

## API

Traefik API Gateway (`:8080`) routes requests by path prefix. Service ports are
not published to the host; clients should use the gateway.

Order Service (`:8001`): `POST /api/v1/orders`, `GET /api/v1/orders`, `GET /api/v1/orders/:id`, `GET /api/v1/orders/:id/status`

Create order body (stock is reserved by `variant_id`):
```json
{
  "customer_id": "uuid",
  "items": [{ "product_id": "uuid", "variant_id": "uuid", "quantity": 2 }]
}
```

Inventory Service (`:8002`): `POST /api/v1/products`, `GET /api/v1/products`, `GET /api/v1/products/:id`, `POST /api/v1/products/:id/variants`, `GET /api/v1/variants/:variant_id`, `PATCH /api/v1/products/:id/stock`, `PATCH /api/v1/variants/:variant_id/stock`, `GET /health`

`PATCH /products/:id/stock` body is `{"quantity_delta": -3}` (signed adjustment, never absolute), so a concurrent reservation is not overwritten. Stock that would go negative returns `409`.

All `GET` list endpoints accept `?limit=` (default 50, max 200) and `?offset=`.

Notification Service (`:8003`): `GET /api/v1/notifications`, `GET /api/v1/notifications/:id`, `GET /health`

Catalog Service (`:8004`): `POST /api/v1/products`, `GET /api/v1/products`, `GET /api/v1/products/:id`, `GET /health`

Catalog products include descriptions, materials, brands, categories, collections, tags, images, prices, and required variants. Variants support unique SKUs, sizes XS through XXL, colors, price overrides, and variant images.

Cart Service (`:8005`): `GET /api/v1/carts/:customer_id`, `PUT /api/v1/carts/:customer_id/items/:product_id`, `DELETE /api/v1/carts/:customer_id`, `GET /health`

Payment Service (`:8006`): `POST /api/v1/payments`, `GET /api/v1/payments/:id`, `POST /api/v1/payments/:id/refund`, `GET /health`

Auth Service (`:8008`): `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `GET /api/v1/auth/validate`. Public registration always creates `CUSTOMER`; privileged roles are provisioned through the internal user service endpoint. Access tokens last 15 minutes; refresh tokens are opaque, stored hashed, single-use, and expire after 7 days.

## Reliability rules

- Ack a message only after the DB write commits; on failure, nack/requeue.
- Deduplicate on `event_id` via `processed_events` inside the same transaction as the work.
- Reserve stock with a single conditional `UPDATE ... WHERE stock_quantity >= $n`; never allow negative stock.
- Retry transient failures with backoff; park poison messages in a dead-letter queue.
- Services must start and recover independently — pending events are processed when a consumer comes back up.
- Log `event_id` and `order_id` on every publish and consume.

Note: RabbitMQ publish + PostgreSQL commit is not atomic. Transactional Outbox is the fix — defer until the basic flow works.

## Layout

```
orderflow/
│
├── services/
│   ├── order-service/
│   │   ├── cmd/
│   │   └── internal/
│   │       ├── handler/
│   │       ├── service/
│   │       ├── repository/
│   │       └── messaging/
│   │
│   ├── inventory-service/
│   │   ├── cmd/
│   │   └── internal/
│   │       ├── handler/
│   │       ├── service/
│   │       ├── repository/
│   │       └── messaging/
│   │
│   └── notification-service/
│       ├── cmd/
│       └── internal/
│           ├── handler/
│           ├── service/
│           ├── repository/
│           └── messaging/
│
├── contracts/
│   └── events/
│
├── infrastructure/migrations/
├── docker-compose.yml
├── .env.example
└── README.md
```

## Milestones

1. Order REST API + Postgres (status management).
2. Inventory REST API + stock (no negative stock).
3. RabbitMQ: publish `order.created`, consume in Inventory.
4. Close the loop: inventory result events, order status update, Notification Service.
5. Reliability: idempotency, acks, retries, DLQ, restarts, oversell prevention.
6. Dockerize, Compose, health checks, failure tests, docs.

Start at milestone 1 only. Don't touch RabbitMQ until the Order API works.

## Acceptance

| Scenario | Expected |
|---|---|
| Valid order | `PENDING` created |
| Enough stock | stock reserved, order `COMPLETED` |
| Not enough stock | order `FAILED` |
| Status event | notification saved |
| Inventory down then up | pending work resumes |
| Duplicate event | stock deducted once |
| Two orders, limited stock | stock never negative |
| One service restarts | others keep running |
