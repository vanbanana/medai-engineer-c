CREATE DATABASE IF NOT EXISTS med ENGINE=Atomic;
CREATE TABLE IF NOT EXISTS med.drg_facts (
    id String, dept String, groupCode String, region String, version String,
    weightMilli Int64, days Int64, costCents Int64, baseDays Int64, baseCostCents Int64,
    CONSTRAINT valid CHECK id!='' AND dept!='' AND groupCode!='' AND region!='' AND version!=''
        AND weightMilli>0 AND days>0 AND costCents>=0 AND baseDays>=0 AND baseCostCents>=0
) ENGINE=MergeTree ORDER BY (region,version,id);
-- Never rely on eventual ReplacingMergeTree merges for correctness.
CREATE VIEW IF NOT EXISTS med.drg_unique AS
SELECT region, version, id, any(f.dept) AS dept, any(f.groupCode) AS groupCode,
       any(f.weightMilli) AS weightMilli, any(f.days) AS days, any(f.costCents) AS costCents,
       any(f.baseDays) AS baseDays, any(f.baseCostCents) AS baseCostCents,
       uniqExact(tuple(f.dept,f.groupCode,f.weightMilli,f.days,f.costCents,f.baseDays,f.baseCostCents)) AS variants
FROM med.drg_facts AS f GROUP BY region, version, id;
