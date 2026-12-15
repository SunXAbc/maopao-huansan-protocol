CREATE TABLE IF NOT EXISTS system_options (
 id boolean PRIMARY KEY DEFAULT true CHECK(id), agents boolean NOT NULL DEFAULT false,
 changed timestamptz NOT NULL DEFAULT now()
);
INSERT INTO system_options(id) VALUES(true) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS plans (
 id text PRIMARY KEY, title text UNIQUE NOT NULL, days int NOT NULL CHECK(days BETWEEN 1 AND 3650),
 seats int NOT NULL CHECK(seats BETWEEN 1 AND 200), slots int NOT NULL CHECK(slots BETWEEN 1 AND seats),
 features int NOT NULL CHECK(features BETWEEN 0 AND 511), enabled bool NOT NULL DEFAULT true
);
INSERT INTO plans(id,title,days,seats,slots,features) VALUES
 ('trial','体验版',1,1,1,255),('basic','普通版',30,5,3,511),('pro','高级版',30,20,10,511),('studio','专业版',30,50,30,511) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS members(
 id text PRIMARY KEY, username text NOT NULL, password_hash text NOT NULL,
 role text NOT NULL CHECK(role IN ('admin','agent','user')), parent text REFERENCES members(id),
 plan_id text REFERENCES plans(id), seats int NOT NULL CHECK(seats BETWEEN 1 AND 200),
 slots int NOT NULL CHECK(slots BETWEEN 1 AND seats), features int NOT NULL CHECK(features BETWEEN 0 AND 511),
 expires timestamptz NOT NULL, enabled bool NOT NULL DEFAULT true, note text NOT NULL DEFAULT '',
 must_change bool NOT NULL DEFAULT true, created timestamptz NOT NULL DEFAULT now(), last_login timestamptz,
 archived bool NOT NULL DEFAULT false, generation int NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS member_name ON members(lower(username));
CREATE UNIQUE INDEX IF NOT EXISTS one_admin ON members(role) WHERE role='admin';
CREATE INDEX IF NOT EXISTS child_members ON members(parent);
CREATE TABLE IF NOT EXISTS workspaces (
 owner text PRIMARY KEY REFERENCES members(id), state jsonb NOT NULL,
 profiles int NOT NULL DEFAULT 0, running int NOT NULL DEFAULT 0, updated timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS sessions (
 digest bytea PRIMARY KEY, owner text NOT NULL REFERENCES members(id), ttl timestamptz NOT NULL,
 seen timestamptz NOT NULL DEFAULT now(), generation int NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_owner ON sessions(owner);
CREATE TABLE IF NOT EXISTS cards (
 id text PRIMARY KEY, digest bytea UNIQUE NOT NULL, suffix text NOT NULL, batch text NOT NULL,
 plan_id text REFERENCES plans(id), title text NOT NULL, days int NOT NULL, seats int NOT NULL, slots int NOT NULL,
 features int NOT NULL, bonus int NOT NULL DEFAULT 0, issued timestamptz NOT NULL DEFAULT now(),
 redeemed_by text REFERENCES members(id), used timestamptz, revoked bool NOT NULL DEFAULT false
);
CREATE TABLE IF NOT EXISTS audit (
 at timestamptz DEFAULT clock_timestamp(), actor text, subject text, action text NOT NULL, detail text NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS audit_time ON audit(at DESC);
CREATE TABLE IF NOT EXISTS activation(id boolean PRIMARY KEY CHECK(id), digest bytea NOT NULL);
CREATE TABLE IF NOT EXISTS member_proxies (
 owner text PRIMARY KEY REFERENCES members(id), revision text NOT NULL,
 sealed bytea NOT NULL, enabled boolean NOT NULL DEFAULT false,
 checked_at timestamptz, exit_ip text NOT NULL DEFAULT '', latency_ms int NOT NULL DEFAULT 0
);
