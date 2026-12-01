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
  -d '{"item_id": 1, "quantity": 1, "customer": "smoke-test"}')
ORDER_ID=$(echo "$ORDER_RESP" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
echo "Created smoke-test order #${ORDER_ID}"

# 3. Poll until kitchen-worker processes the order from Redis into Postgres
for _i in $(seq 1 15); do
  STATUS=$(curl -fsS "${BASE_URL}/api/orders/${ORDER_ID}" | python3 -c "import sys,json; print(json.load(sys.stdin).get('status',''))")
  if [ "$STATUS" = "completed" ] || [ "$STATUS" = "ready" ]; then
    echo "Smoke test passed: order #${ORDER_ID} reached status '${STATUS}'"
    exit 0
  fi
  sleep 2
done

echo "ERROR: Order #${ORDER_ID} did not complete within 30s (last status: ${STATUS})"
exit 1
