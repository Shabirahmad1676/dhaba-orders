#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${1:-http://dhaba.test}"
DURATION="${2:-60}"
END=$((SECONDS + DURATION))
TOTAL=0
FAILS=0

echo "Sending continuous traffic to ${BASE_URL} for ${DURATION}s..."
while [ $SECONDS -lt $END ]; do
  TOTAL=$((TOTAL + 1))
  CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/api/orders" \
    -H "Content-Type: application/json" \
    -d "{\"item_id\": 1, \"quantity\": 1, \"customer\": \"load-${TOTAL}\"}" || echo "000")
  if [ "$CODE" != "200" ] && [ "$CODE" != "201" ]; then
    FAILS=$((FAILS + 1))
    echo "[FAIL] Request #${TOTAL} returned HTTP ${CODE}"
  fi
  sleep 0.5
done

echo "Load test complete: ${TOTAL} requests sent, ${FAILS} failed."
[ "$FAILS" -eq 0 ]
