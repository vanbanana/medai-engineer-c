WITH
 (SELECT countIf(variants!=1) FROM med.drg_unique WHERE region={region:String} AND version={version:String}) AS conflicts,
 (SELECT count() FROM (
    SELECT groupCode FROM med.drg_unique WHERE region={region:String} AND version={version:String}
    GROUP BY groupCode
    HAVING uniqExactIf(baseDays,baseDays>0)>1 OR uniqExactIf(baseCostCents,baseCostCents>0)>1
 )) AS baselineConflicts
SELECT
    throwIf(conflicts>0 OR baselineConflicts>0,'conflicting immutable fact or group baseline') AS validation,
    count() AS count, uniqExact(groupCode) AS groups, sum(f.costCents) AS costCents,
    sum(weightMilli)/1000.0/nullIf(count(),0) AS cmi,
    countIf(baseDays>0) AS timeCovered,
    countIf(baseCostCents>0) AS costCovered,
    if(timeCovered=count(),sum(days/nullIf(baseDays,0))/nullIf(count(),0),NULL) AS timeIndex,
    if(costCovered=count(),sum(f.costCents/nullIf(f.baseCostCents,0))/nullIf(count(),0),NULL) AS costIndex
FROM med.drg_unique AS f
WHERE region={region:String} AND version={version:String}
  AND ({dept:String}='' OR dept={dept:String})
SETTINGS output_format_json_quote_64bit_integers=0
FORMAT JSONEachRow;
