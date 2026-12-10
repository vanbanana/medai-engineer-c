\set ON_ERROR_STOP on
DO $$ BEGIN
 IF (SELECT state FROM c_remediation WHERE tenant='A' AND id='same')<>'RESOLVED' OR (SELECT revision FROM c_remediation WHERE tenant='A' AND id='same')<>3 OR (SELECT revision FROM c_remediation WHERE tenant='B' AND id='same')<>1 OR (SELECT count(*) FROM c_remediation_audit)<>2 THEN RAISE EXCEPTION 'restart persistence failed'; END IF;
END $$;
SELECT tenant,id,state,revision FROM c_remediation ORDER BY tenant,id;
SELECT tenant,remediation_id,revision,actor,request_id FROM c_remediation_audit ORDER BY tenant,revision;
