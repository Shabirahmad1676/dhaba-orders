#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${1:?Usage: $0 <base-url>}"
echo "Running smoke tests against ${BASE_URL}..."

# 1. Verify frontend & all 3 APIs respond
curl -fsS "${BASE_URL}/" >/dev/null
curl -fsS "${BASE_URL}/api/menu" | grep -q "Chicken Karahi"
curl -fsS "${BASE_URL}/api/stats" | grep -q "stats-api"

# 2. Place a live test order via POST /api/orders
ORDER_RESP=$(curl -fsS -X POST "${BASE_URL}/api/orders" \
  -H "Content-Type: application/json" \
  -d '{"item": "Chicken Karahi"}')
ORDER_ID=$(echo "$ORDER_RESP" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
echo "Created smoke-test order #${ORDER_ID}"

# 3. Verify the order appears in GET /api/orders
curl -fsS "${BASE_URL}/api/orders" | python3 -c "
import sys, json
orders = json.load(sys.stdin)
match = [o for o in orders if o.get('id') == ${ORDER_ID}]
assert match, 'Order #${ORDER_ID} not found in GET /api/orders'
print(f\"Smoke test passed: order #{match[0]['id']} ({match[0]['item']}) status='{match[0]['status']}'\")
"
