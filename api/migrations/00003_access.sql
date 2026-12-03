-- +goose Up
ALTER TABLE users ADD COLUMN blocked BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN email_verified_at TIMESTAMPTZ;
CREATE TABLE auth_sessions (
 token_hash TEXT PRIMARY KEY,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expires_at TIMESTAMPTZ NOT NULL,
 revoked BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX auth_sessions_user_idx ON auth_sessions(user_id);
CREATE TABLE auth_links (
 token_hash TEXT PRIMARY KEY,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 purpose TEXT NOT NULL CHECK(purpose IN ('invite','reset','verify')),
 expires_at TIMESTAMPTZ NOT NULL,
 consumed_at TIMESTAMPTZ
);
CREATE TABLE account_grants (
 id UUID PRIMARY KEY,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK(kind IN ('pilot','paid')),
 starts_at TIMESTAMPTZ NOT NULL,
 ends_at TIMESTAMPTZ NOT NULL CHECK(ends_at>starts_at),
 source TEXT UNIQUE,
 revoked BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX account_grants_user_idx ON account_grants(user_id,ends_at);
CREATE TABLE usage_reservations (
 id UUID PRIMARY KEY,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 grant_id UUID NOT NULL REFERENCES account_grants(id),
 metric TEXT NOT NULL CHECK(metric IN ('pdf','import_pages')),
 units INTEGER NOT NULL CHECK(units>0),
 idempotency_key TEXT NOT NULL,
 request_hash TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('reserved','completed','released')),
 expires_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(user_id,metric,idempotency_key)
);
CREATE INDEX usage_grant_idx ON usage_reservations(grant_id,metric,state);
CREATE TABLE rate_limits (
 scope TEXT NOT NULL,
 key_hash TEXT NOT NULL,
 bucket TIMESTAMPTZ NOT NULL,
 count INTEGER NOT NULL,
 PRIMARY KEY(scope,key_hash,bucket)
);
-- +goose Down
DROP TABLE rate_limits;
DROP TABLE usage_reservations;
DROP TABLE account_grants;
DROP TABLE auth_links;
DROP TABLE auth_sessions;
ALTER TABLE users DROP COLUMN email_verified_at;
ALTER TABLE users DROP COLUMN blocked;
