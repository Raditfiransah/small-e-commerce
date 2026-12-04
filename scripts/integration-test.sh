#!/usr/bin/env bash
# End-to-end flow: catalog -> inventory -> order -> payment -> refund.
# Usage: ./scripts/integration-test.sh
set -euo pipefail

GATEWAY_URL=${GATEWAY_URL:-http://localhost:8080}
DEADLINE=${DEADLINE:-90}
STAMP=$(date +%s)
CUSTOMER_EMAIL="customer-${STAMP}@example.com"
ADMIN_EMAIL="admin-${STAMP}@example.com"
PASSWORD='integration-password'

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

wait_gateway() {
	for _ in $(seq 1 "$DEADLINE"); do
		if curl -fsS "$GATEWAY_URL/ping" >/dev/null 2>&1; then
			return 0
		fi
		sleep 1
	done
	fail "gateway did not become healthy in ${DEADLINE}s"
}

register() {
	curl -fsS -X POST "$GATEWAY_URL/api/v1/auth/register" \
		-H 'Content-Type: application/json' \
		-d "{\"email\":\"$1\",\"name\":\"Integration $1\",\"password\":\"$PASSWORD\"}" >/dev/null
}

login() {
	curl -fsS -X POST "$GATEWAY_URL/api/v1/auth/login" \
		-H 'Content-Type: application/json' \
		-d "{\"email\":\"$1\",\"password\":\"$PASSWORD\"}" | jq -r .access_token
}

user_id_of() {
	curl -fsS "$GATEWAY_URL/api/v1/auth/validate" -H "Authorization: Bearer $1" | jq -r .user_id
}

wait_status() { # order_id expected token
	local status=""
	for _ in $(seq 1 "$DEADLINE"); do
		status=$(curl -fsS "$GATEWAY_URL/api/v1/orders/$1/status" \
			-H "Authorization: Bearer $3" | jq -r .status)
		if [ "$status" = "$2" ]; then
			return 0
		fi
		sleep 1
	done
	fail "order $1 stayed $status, want $2"
}

stock_of() { # product_id admin_token
	curl -fsS "$GATEWAY_URL/api/v1/products/$1" \
		-H "Authorization: Bearer $2" | jq -r .stock_quantity
}

expect_status() { # expected method path token body
	local got
	got=$(curl -sS -o /dev/null -w '%{http_code}' -X "$2" "$GATEWAY_URL$3" \
		-H "Authorization: Bearer $4" -H 'Content-Type: application/json' -d "$5")
	[ "$got" = "$1" ] || fail "$2 $3 returned $got, want $1"
}

echo "== health"
wait_gateway

echo "== register users"
register "$CUSTOMER_EMAIL"
register "$ADMIN_EMAIL"
docker compose exec -T postgres psql -U "${POSTGRES_USER:-orderflow}" -d user_db -c \
	"UPDATE users SET role='ADMIN' WHERE email='$ADMIN_EMAIL';" >/dev/null

CUSTOMER_TOKEN=$(login "$CUSTOMER_EMAIL")
ADMIN_TOKEN=$(login "$ADMIN_EMAIL")
CUSTOMER_ID=$(user_id_of "$CUSTOMER_TOKEN")
echo "customer_id=$CUSTOMER_ID"

echo "== create catalog product"
catalog=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/catalog/products" \
	-H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
	-d "{\"name\":\"integration-tee-$STAMP\",\"description\":\"\",\"material\":\"\",\"brand\":\"FORM\",\"categories\":[],\"collections\":[],\"tags\":[],\"images\":[],\"price\":100000,\"variants\":[{\"sku\":\"IT-$STAMP-M\",\"size\":\"M\",\"color\":\"Black\",\"price\":100000,\"images\":[]}]}")
catalog_id=$(echo "$catalog" | jq -r .id)
catalog_variant_id=$(echo "$catalog" | jq -r '.variants[0].id')
[ "$catalog_id" != "null" ] || fail "catalog product was not created"

echo "== sync catalog to inventory"
inventory=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/products/sync" \
	-H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
	-d "{\"catalog_product_id\":\"$catalog_id\",\"name\":\"integration-tee-$STAMP\",\"price\":100000,\"variants\":[{\"catalog_variant_id\":\"$catalog_variant_id\",\"sku\":\"IT-$STAMP-M\",\"size\":\"M\",\"color\":\"Black\",\"price\":100000}]}")
product_id=$(echo "$inventory" | jq -r .id)
variant_id=$(echo "$inventory" | jq -r '.variants[0].id')
[ "$product_id" != "null" ] || fail "inventory product was not created"

echo "== stock variant"
curl -fsS -X PATCH "$GATEWAY_URL/api/v1/variants/$variant_id/stock" \
	-H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
	-d '{"quantity_delta":10}' >/dev/null
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "10" ] || fail "variant stock did not reach 10"

echo "== order with enough stock"
order=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/orders" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" -H 'Content-Type: application/json' \
	-d "{\"items\":[{\"product_id\":\"$product_id\",\"variant_id\":\"$variant_id\",\"quantity\":2}]}")
order_id=$(echo "$order" | jq -r .id)
wait_status "$order_id" STOCK_RESERVED "$CUSTOMER_TOKEN"
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "8" ] || fail "stock is $(stock_of "$product_id" "$ADMIN_TOKEN"), want 8"

echo "== pay for order"
order_total=$(curl -fsS "$GATEWAY_URL/api/v1/orders/$order_id" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" | jq -r .total_amount)
payment=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/payments" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" -H 'Content-Type: application/json' \
	-d "{\"order_id\":\"$order_id\",\"amount\":$order_total,\"currency\":\"IDR\",\"idempotency_key\":\"order-$order_id\"}")
payment_id=$(echo "$payment" | jq -r .id)
wait_status "$order_id" COMPLETED "$CUSTOMER_TOKEN"

echo "== admin cannot pay"
expect_status 403 POST "/api/v1/payments" "$ADMIN_TOKEN" \
	"{\"order_id\":\"$order_id\",\"amount\":$order_total,\"currency\":\"IDR\",\"idempotency_key\":\"admin-$order_id\"}"

echo "== refund requires a customer request"
expect_status 409 POST "/api/v1/payments/$payment_id/refund" "$ADMIN_TOKEN" '{}'

echo "== customer requests refund"
curl -fsS -X POST "$GATEWAY_URL/api/v1/orders/$order_id/refund-request" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" -H 'Content-Type: application/json' \
	-d '{"reason":"integration test"}' >/dev/null
wait_status "$order_id" REFUND_REQUESTED "$CUSTOMER_TOKEN"

echo "== admin refunds and returns goods to stock"
curl -fsS -X POST "$GATEWAY_URL/api/v1/payments/$payment_id/refund" \
	-H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
	-d '{"restock_items":true}' >/dev/null
wait_status "$order_id" REFUNDED "$CUSTOMER_TOKEN"
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "10" ] || fail "refund did not restore stock to 10"

echo "== order beyond stock is rejected"
oversell=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/orders" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" -H 'Content-Type: application/json' \
	-d "{\"items\":[{\"product_id\":\"$product_id\",\"variant_id\":\"$variant_id\",\"quantity\":999}]}")
oversell_id=$(echo "$oversell" | jq -r .id)
wait_status "$oversell_id" FAILED "$CUSTOMER_TOKEN"
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "10" ] || fail "rejected order changed stock"

echo "== cancel releases reserved stock"
cancel_order=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/orders" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" -H 'Content-Type: application/json' \
	-d "{\"items\":[{\"product_id\":\"$product_id\",\"variant_id\":\"$variant_id\",\"quantity\":1}]}")
cancel_id=$(echo "$cancel_order" | jq -r .id)
wait_status "$cancel_id" STOCK_RESERVED "$CUSTOMER_TOKEN"
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "9" ] || fail "cancel order did not reserve stock"
curl -fsS -X POST "$GATEWAY_URL/api/v1/orders/$cancel_id/cancel" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" -H 'Content-Type: application/json' -d '{}' >/dev/null
wait_status "$cancel_id" CANCELLED "$CUSTOMER_TOKEN"
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "10" ] || fail "cancel did not release stock to 10"

echo "== declined payment releases reserved stock"
decline_order=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/orders" \
	-H "Authorization: Bearer $CUSTOMER_TOKEN" -H 'Content-Type: application/json' \
	-d "{\"items\":[{\"product_id\":\"$product_id\",\"variant_id\":\"$variant_id\",\"quantity\":1}]}")
decline_id=$(echo "$decline_order" | jq -r .id)
wait_status "$decline_id" STOCK_RESERVED "$CUSTOMER_TOKEN"
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "9" ] || fail "decline order did not reserve stock"
expect_status 402 POST "/api/v1/payments" "$CUSTOMER_TOKEN" \
	"{\"order_id\":\"$decline_id\",\"amount\":0,\"currency\":\"IDR\",\"idempotency_key\":\"decline-$decline_id\",\"simulate_failure\":true}"
wait_status "$decline_id" CANCELLED "$CUSTOMER_TOKEN"
[ "$(stock_of "$product_id" "$ADMIN_TOKEN")" = "10" ] || fail "declined payment did not release stock to 10"

echo "== notification recorded"
curl -fsS "$GATEWAY_URL/api/v1/notifications?limit=200" \
	-H "Authorization: Bearer $ADMIN_TOKEN" |
	jq -e --arg id "$order_id" 'any(.[]; .order_id == $id)' >/dev/null ||
	fail "no notification for order $order_id"

echo "PASS"
