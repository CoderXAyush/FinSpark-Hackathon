-- FinSpark OLAP store: time-series telemetry optimized for tenant-scoped analytics.
-- MergeTree with monthly partitions; ORDER BY supports tenant isolation + time-range scans.

CREATE DATABASE IF NOT EXISTS finspark;

CREATE TABLE IF NOT EXISTS finspark.telemetry_events
(
    tenant_id String,
    user_hash String,
    feature_id String,
    event_ts DateTime64(3, 'UTC'),
    event_type LowCardinality(String) DEFAULT 'feature_invocation',
    session_id String DEFAULT '',
    journey_id String DEFAULT '',
    channel LowCardinality(String) DEFAULT 'unknown',
    deployment_mode LowCardinality(String) DEFAULT 'cloud',
    metadata Map(String, String),
    ingested_at DateTime64(3, 'UTC') DEFAULT now64(3)
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_ts)
ORDER BY (tenant_id, event_ts, feature_id, user_hash)
TTL toDateTime(event_ts) + INTERVAL 730 DAY
SETTINGS index_granularity = 8192;

-- Optional: faster funnel / heatmap rollups (can be populated by MV or batch jobs later).
CREATE TABLE IF NOT EXISTS finspark.daily_feature_usage
(
    tenant_id String,
    day Date,
    feature_id String,
    unique_users AggregateFunction(uniq, String),
    event_count UInt64
)
ENGINE = AggregatingMergeTree
PARTITION BY toYYYYMM(day)
ORDER BY (tenant_id, day, feature_id)
SETTINGS index_granularity = 8192;
