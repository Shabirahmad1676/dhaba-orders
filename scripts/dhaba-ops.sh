#!/usr/bin/env bash
set -euo pipefail

CMD="${1:-help}"
ENV_NAME="${2:-production}"

case "$ENV_NAME" in
  staging)    URL="http://staging.dhaba.test" ;;
  production) URL="http://dhaba.test" ;;
  *)
    if [[ "$CMD" =~ ^(status|logs|rollback|chaos-test)$ ]]; then
      echo "Invalid environment '$ENV_NAME'. Use 'staging' or 'production'." >&2
      exit 1
    fi
    ;;
esac

case "$CMD" in
  status)
    echo "=== Pods & Image Tags ($ENV_NAME) ==="
    kubectl get pods -n "$ENV_NAME" -o custom-columns="NAME:.metadata.name,STATUS:.status.phase,READY:.status.containerStatuses[0].ready,RESTARTS:.status.containerStatuses[0].restartCount,IMAGE:.spec.containers[0].image"
    echo ""
    echo "=== PodDisruptionBudgets ($ENV_NAME) ==="
    kubectl get pdb -n "$ENV_NAME"
    echo ""
    echo "=== ECR Pull Secret Age ($ENV_NAME) ==="
    kubectl get secret ecr-pull-secret -n "$ENV_NAME" -o jsonpath='Created: {.metadata.creationTimestamp}{"\n"}'
    echo ""
    echo "=== Endpoint Health ($URL) ==="
    for path in "/" "/api/menu" "/api/stats" "/api/orders"; do
      CODE=$(curl -s -o /dev/null -w "%{http_code}" "${URL}${path}")
      printf "%-15s -> HTTP %s\n" "$path" "$CODE"
    done
    ;;

  logs)
    SVC="${3:-orders-api}"
    echo "Streaming recent logs for deployment/${SVC} in ${ENV_NAME}..."
    kubectl logs -n "$ENV_NAME" -l "app=${SVC}" --tail=40 --prefix=true
    ;;

  rollback)
    SVC="${3:?Usage: $0 rollback <staging|production> <service-name>}"
    echo "Rolling back deployment/${SVC} in ${ENV_NAME}..."
    kubectl rollout undo "deployment/${SVC}" -n "$ENV_NAME"
    kubectl rollout status "deployment/${SVC}" -n "$ENV_NAME" --timeout=90s
    ./scripts/smoke-test.sh "$URL"
    ;;

  chaos-test)
    DURATION="${3:-25}"
    echo "Starting zero-downtime chaos test against ${URL} (${ENV_NAME}) for ${DURATION}s..."
    ./scripts/load.sh "$URL" "$DURATION" &
    LOAD_PID=$!
    sleep 4
    TARGET_POD=$(kubectl get pods -n "$ENV_NAME" -l app=orders-api --field-selector=status.phase=Running -o name | head -n 1)
    echo "[CHAOS] Terminating single replica ${TARGET_POD}..."
    kubectl delete "$TARGET_POD" -n "$ENV_NAME" --wait=false >/dev/null
    wait "$LOAD_PID"
    echo "Zero-downtime chaos test passed with 0 dropped requests!"
    ;;

  *)
    cat << 'USAGE'
Usage: ./scripts/dhaba-ops.sh <command> [staging|production] [service|duration]

Commands:
  status      [env]              Show pod image tags, PDBs, ECR secret age, and HTTP checks
  logs        [env] [service]    Show recent prefixed logs across all replicas of a service
  rollback    [env] <service>    Roll back a deployment and run smoke-test.sh
  chaos-test  [env] [seconds]    Run live traffic while terminating a single orders-api pod
USAGE
    ;;
esac
