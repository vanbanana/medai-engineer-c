CREATE TABLE IF NOT EXISTS c_workorder (
 scope text NOT NULL, id text NOT NULL, dept_id text NOT NULL,
 body jsonb NOT NULL,
 PRIMARY KEY(scope,id)
);
CREATE INDEX IF NOT EXISTS c_workorder_scope_dept ON c_workorder(scope,dept_id,id);
CREATE TABLE IF NOT EXISTS c_workorder_review (
 scope text NOT NULL, id text NOT NULL, request_id text NOT NULL,
 revision bigint NOT NULL, request jsonb NOT NULL, event jsonb NOT NULL, result jsonb NOT NULL,
 PRIMARY KEY(scope,id,request_id),
 UNIQUE(scope,id,revision),
 FOREIGN KEY(scope,id) REFERENCES c_workorder(scope,id)
);
