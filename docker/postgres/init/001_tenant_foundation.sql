-- PostgreSQL: tenant metadata, consent, API identity (hashed keys), RBAC placeholders, audit trail.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Core tenant registry (strict isolation key = id / external_tenant_id).
CREATE TABLE IF NOT EXISTS tenants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id     TEXT NOT NULL UNIQUE,
    display_name    TEXT NOT NULL,
    tenant_consent  BOOLEAN NOT NULL DEFAULT FALSE,
    deployment_mode TEXT NOT NULL DEFAULT 'cloud'
        CHECK (deployment_mode IN ('cloud', 'on_prem', 'hybrid')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_tenants_external_id ON tenants (external_id);

-- API keys: store only a hash; raw keys never persisted after bootstrap in production workflows.
CREATE TABLE IF NOT EXISTS tenant_api_keys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    key_hash    TEXT NOT NULL,
    label       TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, key_hash)
);

CREATE INDEX IF NOT EXISTS idx_tenant_api_keys_hash ON tenant_api_keys (key_hash) WHERE is_active = TRUE;

-- RBAC (dashboard / admin API); expanded in later phases.
CREATE TABLE IF NOT EXISTS roles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL UNIQUE,
    description TEXT
);

CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    email       TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, email)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

-- Audit log for telemetry configuration and governance actions.
CREATE TABLE IF NOT EXISTS audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   UUID REFERENCES tenants (id) ON DELETE SET NULL,
    actor_id    UUID,
    action      TEXT NOT NULL,
    resource    TEXT,
    payload     JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_time ON audit_logs (tenant_id, created_at DESC);

-- Seed baseline roles for local / demo use.
INSERT INTO roles (name, description) VALUES
    ('tenant_admin', 'Full access within a tenant'),
    ('analyst', 'Read analytics and exports'),
    ('viewer', 'Read-only dashboards')
ON CONFLICT (name) DO NOTHING;

-- Demo tenant + API key hash placeholder (replace in real env via app bootstrap).
-- key_hash below is SHA256 hex of "demo-api-key" (echo -n | sha256sum) for local testing only.
INSERT INTO tenants (external_id, display_name, tenant_consent, deployment_mode)
VALUES ('demo-tenant-001', 'Demo Tenant', TRUE, 'on_prem')
ON CONFLICT (external_id) DO NOTHING;

-- Link demo API key to demo tenant if present.
INSERT INTO tenant_api_keys (tenant_id, key_hash, label)
SELECT t.id, 'ca6f2e39b2ff141859b18bb5283aadd5093c8ede2869f3656231a054e54bfc22', 'demo-local'
FROM tenants t
WHERE t.external_id = 'demo-tenant-001'
ON CONFLICT (tenant_id, key_hash) DO NOTHING;
