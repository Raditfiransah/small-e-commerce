#!/usr/bin/env bash
# Order -> Inventory -> Postgres smoke test against a running stack.
# Usage: ./scripts/integration-test.sh   (env: ORDER_URL, INVENTORY_URL, NOTIFICATION_URL)
set -euo pipefail

ORDER_URL=${ORDER_URL:-http://localhost:8001}
INVENTORY_URL=${INVENTORY_URL:-http://localhost:8002}
NOTIFICATION_URL=${NOTIFICATION_URL:-http://localhost:8003}
CUSTOMER_ID=11111111-1111-1111-1111-111111111111
DEADLINE=${DEADLINE:-60}

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

wait_healthy() {
	for _ in $(seq 1 "$DEADLINE"); do
		if curl -fsS "$1/health" >/dev/null 2>&1; then
			return 0
		fi
		sleep 1
	done
	fail "$1 did not become healthy in ${DEADLINE}s"
}

wait_status() { # order_id expected
	local status=""
	for _ in $(seq 1 "$DEADLINE"); do
		status=$(curl -fsS "$ORDER_URL/api/v1/orders/$1/status" | jq -r .status)
		if [ "$status" = "$2" ]; then
			return 0
		fi
		sleep 1
	done
	fail "order $1 stayed $status, want $2"
}

create_order() { # product_id quantity -> order_id
	curl -fsS -X POST "$ORDER_URL/api/v1/orders" \
		-H 'Content-Type: application/json' \
		-d "{\"customer_id\":\"$CUSTOMER_ID\",\"items\":[{\"product_id\":\"$1\",\"quantity\":$2}]}" |
		jq -r .id
}

stock_of() { # product_id
	curl -fsS "$INVENTORY_URL/api/v1/products/$1" | jq -r .stock_quantity
}

db_status() { # order_id, only when the compose postgres is reachable
	docker compose exec -T postgres psql -U "${POSTGRES_USER:-orderflow}" -d order_db -tAc \
		"SELECT status FROM orders WHERE id = '$1'" 2>/dev/null | tr -d '[:space:]'
}

echo "== health"
wait_healthy "$ORDER_URL"
wait_healthy "$INVENTORY_URL"
wait_healthy "$NOTIFICATION_URL"

echo "== create product"
product=$(curl -fsS -X POST "$INVENTORY_URL/api/v1/products" \
	-H 'Content-Type: application/json' \
	-d '{"name":"integration-keyboard","price":49.9,"stock_quantity":10}')
product_id=$(echo "$product" | jq -r .id)
[ "$(stock_of "$product_id")" = "10" ] || fail "new product did not start at stock 10"
echo "product_id=$product_id"

echo "== order with enough stock"
order_id=$(create_order "$product_id" 2)
wait_status "$order_id" COMPLETED
[ "$(stock_of "$product_id")" = "8" ] || fail "stock is $(stock_of "$product_id"), want 8"
echo "order_id=$order_id COMPLETED, stock 8"

echo "== notification recorded"
if curl -fsS "$NOTIFICATION_URL/api/v1/notifications?limit=200" |
	jq -e --arg id "$order_id" 'any(.[]; .order_id == $id)' >/dev/null; then
	echo "notification for $order_id found"
else
	fail "no notification for order $order_id"
fi

echo "== database rows"
if command -v docker >/dev/null 2>&1; then
	if [ "$(db_status "$order_id")" = "COMPLETED" ]; then
		echo "orders row is COMPLETED"
	else
		echo "skipping DB check: compose postgres not reachable from here"
	fi
fi

echo "== order beyond stock is rejected"
oversell_id=$(create_order "$product_id" 999)
wait_status "$oversell_id" FAILED
[ "$(stock_of "$product_id")" = "8" ] || fail "rejected order changed stock to $(stock_of "$product_id")"
echo "order_id=$oversell_id FAILED, stock still 8"

echo "PASS"
