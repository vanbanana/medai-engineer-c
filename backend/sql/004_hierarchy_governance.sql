CREATE TABLE IF NOT EXISTS c_hierarchy_pack (
 version text PRIMARY KEY, sha256 text NOT NULL, content bytea NOT NULL, submitter text NOT NULL
);
CREATE TABLE IF NOT EXISTS c_hierarchy_active (
 singleton boolean PRIMARY KEY CHECK(singleton), version text REFERENCES c_hierarchy_pack(version),
 generation bigint NOT NULL CHECK(generation>=0)
);
INSERT INTO c_hierarchy_active(singleton,generation) VALUES(true,0) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS c_hierarchy_activation (
 request_id text PRIMARY KEY, request jsonb NOT NULL, before_version text REFERENCES c_hierarchy_pack(version),
 after_version text NOT NULL REFERENCES c_hierarchy_pack(version),
 generation bigint UNIQUE NOT NULL, reviewer text NOT NULL, at timestamptz NOT NULL
);
