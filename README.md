# Dhaba Orders — End-to-End Kubernetes & DevSecOps Pipeline

A polyglot microservices order-management system deployed to **k3s** via an automated **GitHub Actions CI/CD** pipeline, **AWS ECR** (`ap-south-1`), and **Kustomize** multi-environment overlays (`staging` and `production`), backed by automated security gates, least-privilege Kubernetes RBAC, and zero-downtime chaos verification.

---

## Architecture Overview

```text
                        ┌───────────────────────────────────────────┐
                        │           GitHub Actions (CI/CD)          │
                        │  Lint/Test ─► Trivy Scan ─► ECR ─► k3s CD │
                        └─────────────────────┬─────────────────────┘
                                              │
                         Traefik Ingress (staging.dhaba.test / dhaba.test)
                                              │
                   ┌──────────────────────────┼──────────────────────────┐
                   ▼                          ▼                          ▼
          ┌─────────────────┐        ┌─────────────────┐        ┌─────────────────┐
          │       web       │        │    menu-api     │        │   orders-api    │
          │ React + Nginx   │        │    (Node.js)    │        │      (Go)       │
          │  (Unprivileged) │        │                 │        │  2x Replicas    │
          └─────────────────┘        └─────────────────┘        └────────┬────────┘
                                                                         │
                   ┌──────────────────────────┬──────────────────────────┘
                   ▼                          ▼
          ┌─────────────────┐        ┌─────────────────┐        ┌─────────────────┐
          │   PostgreSQL    │        │      Redis      │        │ kitchen-worker  │
          │  (StatefulSet)  │        │  (StatefulSet)  │        │    (Python)     │
          └─────────────────┘        └─────────────────┘        └─────────────────┘
                                                                         │
                                                                ┌─────────────────┐
                                                                │    stats-api    │
                                                                │   (PHP-FPM)     │
                                                                └─────────────────┘
With `DHB-18` merged, here is a clean, recruiter- and interviewer-ready `README.md` tailored directly to your `dhaba-orders` polyglot stack, AWS ECR (`ap-south-1`), `k3s` Kustomize overlays, Trivy/hadolint DevSecOps gates, least-privilege RBAC, and `scripts/dhaba-ops.sh` operational CLI.

### 1. Write `README.md`

```bash
cd ~/projects/dhaba-orders
cat << 'EOF' > README.md
# Dhaba Orders — End-to-End Kubernetes & DevSecOps Pipeline

A polyglot microservices order-management system deployed to **k3s** via an automated **GitHub Actions CI/CD** pipeline, **AWS ECR** (`ap-south-1`), and **Kustomize** multi-environment overlays (`staging` and `production`), backed by automated security gates, least-privilege Kubernetes RBAC, and zero-downtime chaos verification.

---

## Architecture Overview

```text
                        ┌───────────────────────────────────────────┐
                        │           GitHub Actions (CI/CD)          │
                        │  Lint/Test ─► Trivy Scan ─► ECR ─► k3s CD │
                        └─────────────────────┬─────────────────────┘
                                              │
                         Traefik Ingress (staging.dhaba.test / dhaba.test)
                                              │
                   ┌──────────────────────────┼──────────────────────────┐
                   ▼                          ▼                          ▼
          ┌─────────────────┐        ┌─────────────────┐        ┌─────────────────┐
          │       web       │        │    menu-api     │        │   orders-api    │
          │ React + Nginx   │        │    (Node.js)    │        │      (Go)       │
          │  (Unprivileged) │        │                 │        │  2x Replicas    │
          └─────────────────┘        └─────────────────┘        └────────┬────────┘
                                                                         │
                   ┌──────────────────────────┬──────────────────────────┘
                   ▼                          ▼
          ┌─────────────────┐        ┌─────────────────┐        ┌─────────────────┐
          │   PostgreSQL    │        │      Redis      │        │ kitchen-worker  │
          │  (StatefulSet)  │        │  (StatefulSet)  │        │    (Python)     │
          └─────────────────┘        └─────────────────┘        └─────────────────┘
                                                                         │
                                                                ┌─────────────────┐
                                                                │    stats-api    │
                                                                │   (PHP-FPM)     │
                                                                └─────────────────┘

```

### Microservices Stack

| Service | Runtime & Framework | Responsibility |
| --- | --- | --- |
| **`web`** | React 18, Vite, Nginx (`unprivileged:alpine`) | Storefront UI (PKR menu ordering) and live Kubernetes pod telemetry inspector |
| **`menu-api`** | Node.js / Express | Serves restaurant menu catalog (`Chicken Karahi`, `Mutton Shinwari`, `Garlic Naan`) |
| **`orders-api`** | Go (`net/http`) | Accepts `POST /api/orders` and serves live order state across multi-replica deployments |
| **`kitchen-worker`** | Python | Asynchronous background order processor |
| **`stats-api`** | PHP-FPM + Nginx | Exposes `/api/stats` service health, build SHA, and active serving pod hostname |
| **State Layer** | PostgreSQL & Redis (`StatefulSet`) | Persistent storage and queue/cache layer isolated per namespace |

---

## CI/CD Pipeline & Environment Promotion

Every Pull Request and merge to `main` flows through four automated stages:

1. **Stage 1 — Static Analysis & Unit Tests:** Runs `eslint` + `vitest` (`web`), `go test` (`orders-api`), `pytest` (`kitchen-worker`), `hadolint` on all Dockerfiles, and `shellcheck` on operational scripts.
2. **Stage 2 — Kubernetes Manifest Validation:** Validates base and Kustomize overlay renders (`staging` and `production`) against Kubernetes schemas using `kubeconform`.
3. **Stage 3 — Immutable Build & Container Security Gate:** Builds all 5 service images tagged with `${{ github.sha }}` (never `:latest`), runs **Trivy** (`--severity CRITICAL --exit-code 1`) to block vulnerable base packages before push, and pushes clean images to **AWS ECR** (`ap-south-1`).
4. **Stage 4 — Continuous Deployment & Auto-Rollback:**
* **Staging (`http://staging.dhaba.test`):** Automatically rolls out new SHA tags via `kustomize edit set image`, runs multi-replica `./scripts/smoke-test.sh`, and triggers an automatic `kubectl rollout undo` if health or functional checks fail.
* **Production (`http://dhaba.test`):** Pauses behind a GitHub Environment approval gate, promotes the exact verified SHA images to `production` (2 replicas + `PodDisruptionBudget` `minAvailable: 1`), and verifies live endpoints.



---

## Security & Operational Controls

* **Least-Privilege CD RBAC:** Deployments execute under a scoped `github-cd-deployer` `ServiceAccount` restricted strictly to `deployments`, `replicasets`, and `pods` inside `staging` and `production`—with zero `cluster-admin` privileges.
* **Automated ECR Credential Rotation:** An `ecr-token-refresh` `CronJob` in the `ops` namespace refreshes `ecr-pull-secret` every 6 hours across namespaces so 12-hour AWS ECR tokens never expire.
* **Hardened Non-Root Containers:** All workloads run as non-root users (`USER 101` / `1000`) with Alpine package upgrades applied at build time and readiness/liveness probes enforced.
* **High Availability & Chaos Verification:** Production workloads enforce `PodDisruptionBudgets` (`minAvailable: 1`) and rolling update policies verified under continuous HTTP load (`0` dropped requests during live replica termination).

---

## Day-2 Operations CLI (`scripts/dhaba-ops.sh`)

```bash
# Inspect active pod SHA image tags, PDBs, ECR secret age, and HTTP endpoint health
./scripts/dhaba-ops.sh status production

# Stream prefixed logs across all replicas of a microservice
./scripts/dhaba-ops.sh logs production orders-api

# Trigger a zero-downtime chaos test (terminates a live replica under continuous load)
./scripts/dhaba-ops.sh chaos-test production 25

# Roll back a deployment to its previous healthy revision and re-run smoke tests
./scripts/dhaba-ops.sh rollback production orders-api

```

---

## Repository Structure

```text
dhaba-orders/
├── .github/workflows/       # CI validation, Trivy ECR build/push, and CD promotion pipelines
├── k8s/
│   ├── base/                # Core Deployments, Services, StatefulSets, ConfigMaps, and Ingress
│   ├── overlays/
│   │   ├── staging/         # 1-replica staging configuration (staging.dhaba.test)
│   │   └── production/      # Multi-replica HA configuration + PodDisruptionBudgets (dhaba.test)
│   └── ops/                 # Least-privilege CD RBAC and 6-hour ECR token refresh CronJob
├── scripts/
│   ├── dhaba-ops.sh         # Day-2 cluster status, logs, rollback, and chaos-testing CLI
│   ├── smoke-test.sh        # End-to-end multi-replica HTTP & order creation verification
│   └── load.sh              # Continuous HTTP traffic generator for zero-downtime testing
├── web/                     # React + Vite storefront & live Kubernetes pod inspector
├── menu-api/                # Node.js menu service
├── orders-api/              # Go order management API
├── kitchen-worker/          # Python background order processor
└── stats-api/               # PHP-FPM pod telemetry & stats service

```

