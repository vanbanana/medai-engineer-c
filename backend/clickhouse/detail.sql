WITH
 (SELECT countIf(variants!=1) FROM med.drg_unique WHERE region={region:String} AND version={version:String}) AS conflicts
SELECT throwIf(conflicts>0,'conflicting immutable fact') AS validation,
       id,dept,groupCode,region,version,weightMilli,days,costCents,baseDays,baseCostCents
FROM med.drg_unique
WHERE region={region:String} AND version={version:String}
  AND ({dept:String}='' OR dept={dept:String})
ORDER BY id
SETTINGS output_format_json_quote_64bit_integers=0
FORMAT JSONEachRow;
