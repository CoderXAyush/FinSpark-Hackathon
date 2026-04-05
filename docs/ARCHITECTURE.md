# FinSpark Feature Intelligence — architecture

## Data flow

```mermaid
flowchart LR
  subgraph edge [On-Prem or Tenant Edge]
    SDK[Clients / SDKs]
    ING[ingestion-api Go]
    R[(Redis cache)]
    SDK --> ING
    ING --> R
  end
  subgraph buffer [Buffer]
    K[Kafka events topic]
  end
  subgraph olap [Analytics plane]
    C[kafka-consumer]
    CH[(ClickHouse)]
    C --> CH
  end
  subgraph meta [Governance]
    PG[(PostgreSQL)]
  end
  subgraph fed [Federation]
    SW[sync-worker]
    EP["/api/federation/sync (dashboard)"]
    SW --> EP
  end
  subgraph ui [Experience]
    UI[Next.js dashboard]
    UI --> CH
    UI --> PG
  end
  ING --> K
  K --> C
  CH --> SW
  PG -.->|API key sync at startup| R
```

*Taller “request path” variant (good for docs / PPT export):*

```mermaid
flowchart TB
  APP[Clients / Postman / curl]
  API[ingestion-api]
  REDIS[(Redis)]
  PG[(Postgres)]
  K[Kafka: events topic]
  CON[kafka-consumer]
  CH[(ClickHouse: finspark.telemetry_events)]
  DASH[Next.js dashboard + API routes]
  SW[sync-worker]

  PG -->|startup: sync key hashes| REDIS
  APP -->|POST /v1/events + X-API-Key| API
  API -->|auth + consent + tenant + PII mask| REDIS
  API -->|async produce| K
  K -->|consume + batch| CON
  CON -->|INSERT| CH
  DASH -->|server-side queries| CH
  DASH -->|tenant registry| PG
  CH -->|aggregate SELECT| SW
  SW -->|POST rollups| DASH
```

## Components

| Component        | Role |
|-----------------|------|
| **ingestion-api** | Fiber HTTP API; Redis consent + API key; PII mask; async Kafka publish. |
| **kafka-consumer** | Batches JSON events into `finspark.telemetry_events`. |
| **sync-worker**    | Aggregates anonymized rollups from ClickHouse; POSTs to central mock API. |
| **dashboard**      | Signed-cookie mock RBAC; API routes query ClickHouse + Postgres. |
| **docker-compose** | Full stack for On-Prem parity. |
| **terraform**      | AWS VPC mock for where MSK/RDS/EKS would attach. |
