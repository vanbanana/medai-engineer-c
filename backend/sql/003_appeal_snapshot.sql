CREATE TABLE IF NOT EXISTS c_audit_snapshot (
 scope text NOT NULL, case_ref text NOT NULL, case_revision text NOT NULL,
 body jsonb NOT NULL, PRIMARY KEY(scope,case_ref,case_revision)
);
-- Denied item references are supplied by a trusted synthetic fixture adapter,
-- never created by public appeal requests.
CREATE TABLE IF NOT EXISTS c_denied_reference (
 scope text NOT NULL, ref text NOT NULL, case_ref text NOT NULL, case_revision text NOT NULL,
 PRIMARY KEY(scope,ref),
 FOREIGN KEY(scope,case_ref,case_revision) REFERENCES c_audit_snapshot(scope,case_ref,case_revision)
);
