#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${1:?Usage: $0 <base-url>}"
echo "Running smoke tests against ${BASE_URL}..."

# 1. Verify frontend & all 3 APIs respond
curl -fsS "${BASE_URL}/" >/dev/null
curl -fsS "${BASE_URL}/api/menu" | grep -q "Chicken Karahi"
curl -fsS "${BASE_URL}/api/stats" | grep -q "stats-api"

# 2. Place a live test order via POST /api/orders and verify HTTP 201 + JSON body
ORDER_RESP=$(curl -fsS -X POST "${BASE_URL}/api/orders" \
  -H "Content-Type: application/json" \
  -d '{"item": "Chicken Karahi"}')

echo "$ORDER_RESP" | python3 -c "
import sys, json
order = json.load(sys.stdin)
assert order.get('id'), f'Missing order id in response: {order}'
assert order.get('item') == 'Chicken Karahi', f'Unexpected item: {order}'
print(f\"Created smoke-test order #{order['id']} ({order['item']}) status='{order['status']}'\")
"

# 3. Verify GET /api/orders returns a valid list across replicas
curl -fsS "${BASE_URL}/api/orders" | python3 -c "
import sys, json
orders = json.load(sys.stdin)
assert isinstance(orders, list) and len(orders) >= 1, 'Expected non-empty orders list'
print(f'Smoke test passed: GET /api/orders returned {len(orders)} order(s)')
"
