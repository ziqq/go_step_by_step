CREATE TABLE IF NOT EXISTS lesson57_jobs (
    id bigint PRIMARY KEY CHECK (id > 0),
    attempt bigint NOT NULL DEFAULT 0 CHECK (attempt >= 0),
    lease_until timestamptz,
    delivered boolean NOT NULL DEFAULT false
);
