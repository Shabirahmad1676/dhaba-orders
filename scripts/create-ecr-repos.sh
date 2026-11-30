#!/usr/bin/env bash
set -euo pipefail

REGION="${AWS_REGION:-ap-south-1}"
PREFIX="dhaba-orders"
SERVICES=(
  "web"
  "menu-api"
  "orders-api"
  "kitchen-worker"
  "stats-api"
  "postgres"
  "redis"
  "ops-monitor"
)

LIFECYCLE_POLICY='{
  "rules": [
    {
      "rulePriority": 1,
      "description": "Keep only the newest 20 images",
      "selection": {
        "tagStatus": "any",
        "countType": "imageCountMoreThan",
        "countNumber": 20
      },
      "action": {
        "type": "expire"
      }
    }
  ]
}'

for svc in "${SERVICES[@]}"; do
  repo="${PREFIX}/${svc}"
  if aws ecr describe-repositories --repository-names "$repo" --region "$REGION" >/dev/null 2>&1; then
    echo "Repository already exists: $repo"
  else
    echo "Creating repository: $repo"
    aws ecr create-repository \
      --repository-name "$repo" \
      --image-scanning-configuration scanOnPush=true \
      --region "$REGION" >/dev/null
  fi

  aws ecr put-lifecycle-policy \
    --repository-name "$repo" \
    --lifecycle-policy-text "$LIFECYCLE_POLICY" \
    --region "$REGION" >/dev/null
done

echo "All 8 ECR repositories are ready."
