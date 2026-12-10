\set ON_ERROR_STOP on
INSERT INTO c_remediation(tenant,id,patient_ref,field,rule_version,state,revision,last_actor) VALUES
('A','same','demo-A','diagnosis','v1','OPEN',1,'creator'),
('B','same','demo-B','diagnosis','v1','OPEN',1,'creator');
SELECT c_move_remediation('A','same',1,'IN_REVIEW','submitter','submitted','ev1','req1');
SELECT c_move_remediation('A','same',1,'IN_REVIEW','submitter','submitted','ev1','req1');
DO $$
BEGIN
 IF (SELECT revision FROM c_remediation WHERE tenant='A' AND id='same')<>2 OR (SELECT revision FROM c_remediation WHERE tenant='B' AND id='same')<>1 OR (SELECT count(*) FROM c_remediation_audit)<>1 THEN RAISE EXCEPTION 'isolation or replay failed'; END IF;
 BEGIN PERFORM c_move_remediation('A','same',2,'RESOLVED','submitter','self','ev1','req2'); RAISE EXCEPTION 'self accepted' USING ERRCODE='XX000'; EXCEPTION WHEN check_violation THEN NULL; END;
 BEGIN PERFORM c_move_remediation('A','same',1,'RESOLVED','reviewer','stale','ev1','req2'); RAISE EXCEPTION 'stale accepted' USING ERRCODE='XX000'; EXCEPTION WHEN check_violation THEN NULL; END;
END $$;
ALTER TABLE c_remediation_audit ADD CONSTRAINT test_failure CHECK(reason<>'forced failure');
DO $$ BEGIN
 BEGIN PERFORM c_move_remediation('A','same',2,'RESOLVED','reviewer','forced failure','ev1','req2'); RAISE EXCEPTION 'audit failure accepted' USING ERRCODE='XX000'; EXCEPTION WHEN check_violation THEN NULL; END;
 IF (SELECT revision FROM c_remediation WHERE tenant='A' AND id='same')<>2 OR (SELECT count(*) FROM c_remediation_audit)<>1 THEN RAISE EXCEPTION 'rollback failed'; END IF;
END $$;
ALTER TABLE c_remediation_audit DROP CONSTRAINT test_failure;
SELECT c_move_remediation('A','same',2,'RESOLVED','reviewer','verified','ev1','req2');
