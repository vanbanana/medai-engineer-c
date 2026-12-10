BEGIN;
CREATE TABLE c_remediation (
 tenant text NOT NULL, id text NOT NULL, patient_ref text NOT NULL, field text NOT NULL, rule_version text NOT NULL,
 state text NOT NULL CHECK(state IN ('OPEN','IN_REVIEW','RESOLVED','DISMISSED')),
 revision bigint NOT NULL CHECK(revision>0), last_actor text NOT NULL,
 PRIMARY KEY(tenant,id)
);
CREATE TABLE c_remediation_audit (
 tenant text NOT NULL, remediation_id text NOT NULL, revision bigint NOT NULL,
 request_id text NOT NULL, prior_state text NOT NULL, next_state text NOT NULL,
 actor text NOT NULL, reason text NOT NULL, evidence text NOT NULL, at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant,remediation_id,revision), UNIQUE(tenant,request_id),
 FOREIGN KEY(tenant,remediation_id) REFERENCES c_remediation(tenant,id)
);
CREATE FUNCTION c_move_remediation(p_tenant text,p_id text,p_expected bigint,p_next text,p_actor text,p_reason text,p_evidence text,p_request text)
RETURNS bigint LANGUAGE plpgsql AS $$
DECLARE r c_remediation%ROWTYPE; a c_remediation_audit%ROWTYPE;
BEGIN
 IF coalesce(btrim(p_tenant),'')='' OR coalesce(btrim(p_id),'')='' OR coalesce(btrim(p_actor),'')='' OR coalesce(btrim(p_reason),'')='' OR coalesce(btrim(p_evidence),'')='' OR coalesce(btrim(p_request),'')='' OR p_expected IS NULL OR p_next IS NULL THEN RAISE EXCEPTION 'invalid fields' USING ERRCODE='23514'; END IF;
 SELECT * INTO r FROM c_remediation WHERE tenant=p_tenant AND id=p_id FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'unknown remediation' USING ERRCODE='23514'; END IF;
 SELECT * INTO a FROM c_remediation_audit WHERE tenant=p_tenant AND request_id=p_request;
 IF FOUND THEN
  IF a.remediation_id=p_id AND a.revision=p_expected+1 AND a.next_state=p_next AND a.actor=p_actor AND a.reason=p_reason AND a.evidence=p_evidence THEN RETURN a.revision; END IF;
  RAISE EXCEPTION 'conflicting replay' USING ERRCODE='23514';
 END IF;
 IF r.revision<>p_expected OR NOT ((r.state='OPEN' AND p_next='IN_REVIEW') OR (r.state='IN_REVIEW' AND p_next IN ('RESOLVED','DISMISSED') AND r.last_actor<>p_actor)) THEN RAISE EXCEPTION 'invalid or stale transition' USING ERRCODE='23514'; END IF;
 UPDATE c_remediation SET state=p_next,revision=r.revision+1,last_actor=p_actor WHERE tenant=p_tenant AND id=p_id;
 INSERT INTO c_remediation_audit(tenant,remediation_id,revision,request_id,prior_state,next_state,actor,reason,evidence) VALUES(p_tenant,p_id,r.revision+1,p_request,r.state,p_next,p_actor,p_reason,p_evidence);
 RETURN r.revision+1;
END $$;
COMMIT;
