# FinSpark Feature Intelligence Framework

Enterprise-style **telemetry ingestion**, **OLAP analytics**, **tenant isolation**, and **federated sync**—with the same containers running locally (On-Prem simulation) or as workloads in a cloud VPC (Terraform mock).

## Quick start (full stack)

```bash
cd docker
cp .env.example .env
docker compose up -d --build
```

Host ports come from **`docker/.env`** (after `cp .env.example .env`, defaults avoid clashes with local services):

- **Dashboard:** http://localhost:13000 — login `demo@finspark.local` / `demo` (mock RBAC; tenant `demo-tenant-001`). (`DASHBOARD_PORT`)
- **Ingestion API:** http://localhost:18080 — `POST /v1/events` with header `X-API-Key: demo-api-key` (hash seeded in Postgres + synced to Redis on ingest startup). (`INGESTION_PORT`)
- **Kafka (host):** `localhost:29093` (`KAFKA_EXTERNAL_PORT`)
- **ClickHouse HTTP:** http://localhost:18123 (`CLICKHOUSE_HTTP_PORT`; not 8123 unless you remove the override)

### Send a sample event

```bash
curl -sS -X POST http://localhost:18080/v1/events \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo-api-key" \
  -d '{
    "tenant_id": "demo-tenant-001",
    "user_hash": "sha256-demo-user-001",
    "feature_id": "lending.application.submit",
    "timestamp": "'"$(date -u +%Y-%m-%dT%H:%M:%SZ)"'",
    "channel": "web",
    "deployment_mode": "on_prem",
    "metadata": { "tier": "enterprise", "region": "us" }
  }'
```

After a few seconds, **kafka-consumer** writes to ClickHouse; refresh the dashboard for DAU / heatmap / funnel charts.

## Monorepo layout

```
finspark-telemetry/
  ingestion-api/     # Go + Fiber, Redis, Kafka producer, PII masking
  kafka-consumer/    # Go consumer → ClickHouse batch insert
  sync-worker/       # Go rollup sync → POST /api/federation/sync
  dashboard/         # Next.js 15, Tailwind, Recharts, API routes
  docker/            # docker-compose.yml, DB/Kafka init
  terraform/         # AWS VPC + subnets (cloud footprint mock)
  docs/              # JSON schema, architecture notes
```

## Environment

All services read from `.env` (see `docker/.env.example`). The same images can be pointed at managed Kafka, Redis, ClickHouse, and RDS by changing URLs and secrets—no code forks required.

## Hackathon evaluation matrix (100 pts) — how this repo maps

| Criterion (weight) | Evidence in this codebase |
|--------------------|---------------------------|
| **Enterprise realism & architectural soundness (20%)** | Microservices boundary: ingest (fast path) vs consumer (durable OLAP) vs dashboard (read model). Postgres for RBAC/tenants/audit; ClickHouse for time-series; Kafka as buffer. See `docs/ARCHITECTURE.md`. |
| **Deployment awareness — On-Prem + Cloud (15%)** | `docker-compose` proves On-Prem/air-gapped style operation; `sync-worker` pushes **aggregated** rollups to a **mock cloud** endpoint (`dashboard` `/api/federation/sync`). `terraform/` defines a VPC/subnets where MSK/EKS/RDS would attach. |
| **Security & compliance (15%)** | API keys stored as **hashes** in Postgres; Redis holds only derived auth payloads; **PII masking** before Kafka (`ingestion-api/internal/pii`); **tenant_id** must match authenticated tenant; federation secret header; signed HTTP-only session cookies for dashboard. |
| **Scalability & multi-tenant readiness (15%)** | Kafka partitioning by `tenant_id` key; ClickHouse `ORDER BY (tenant_id, event_ts, …)`; API routes scope queries with `tenant_id` from session; Redis sub-ms auth path. |
| **Business impact clarity (15%)** | Dashboard surfaces **feature heatmap** (hour × feature), **DAU**, and **funnel-style** feature volume to support adoption and journey questions from the problem statement. |
| **Innovation & practicality (10%)** | Federated sync of **pre-aggregated** rows (not raw events) balances On-Prem constraints with central strategy views. |
| **Ease of deployability (10%)** | Single `docker compose up`; documented ports and demo credentials; Terraform ready for `terraform init && terraform apply` (requires AWS credentials). |

## Terraform (cloud mock)

```bash
cd terraform
terraform init
terraform apply
```

Creates a dedicated VPC, public and private subnets, and routing—documented outputs for attaching managed Kafka, Postgres, Redis, and Kubernetes.

## API & schemas

- Telemetry JSON Schema: `docs/schemas/telemetry-event.schema.json`
- Ingestion: `POST /v1/events` (requires consent + API key)
- Dashboard APIs (session cookie): `/api/analytics/heatmap`, `/api/analytics/dau`, `/api/analytics/funnel`, `/api/tenants`

## Team: Kanyarasi

* **Kumar Ayush Aman**
* **Sriyash Bhaskaruni**
* **Jagruti Kanwar**
