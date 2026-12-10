"""Offline comparison against separately supplied labels, never generate gold."""
import argparse
import json
from pathlib import Path

def validate(rows, group):
    seen=set()
    for r in rows:
        if not isinstance(r,dict) or not isinstance(r.get("id"),str) or not r["id"].strip() or r["id"] in seen:
            raise ValueError("invalid or duplicate ID")
        seen.add(r["id"])
        for key in ("expected","observed"):
            value=r.get(key)
            if group and (not isinstance(value,str) or not value.strip()):
                raise ValueError("group code must be nonempty")
            if not group and type(value) is not bool:
                raise ValueError("rule labels must be boolean")
        if not isinstance(r.get("reason",""),str):
            raise ValueError("reason must be text")

def evaluate(groups,rules,provenance):
    if provenance not in ("synthetic","external_unverified"):
        raise ValueError("unsupported provenance")
    validate(groups,True)
    validate(rules,False)
    mismatch=[{"id":r["id"],"expected":r["expected"],"observed":r["observed"],"reason":r.get("reason","")} for r in groups if r["expected"]!=r["observed"]]
    n=len(groups)
    matched=n-len(mismatch)
    explained=all(r["reason"].strip() for r in mismatch)
    tp=sum(r["expected"] and r["observed"] for r in rules)
    fp=sum(not r["expected"] and r["observed"] for r in rules)
    tn=sum(not r["expected"] and not r["observed"] for r in rules)
    fn=sum(r["expected"] and not r["observed"] for r in rules)
    negatives=fp+tn
    positives=tp+fn
    return {
        "status":"NO_DATA" if not groups or not rules else ("SYNTHETIC_ONLY" if provenance=="synthetic" else "EXTERNAL_UNVERIFIED"),
        "group":{"count":n,"matched":matched,"agreement":matched/n if n else None,
                 "mismatches":mismatch,"m1_gate":bool(n and matched*100>=95*n and explained),
                 "m3_gate":bool(n and matched*100>=98*n and explained)},
        "rules":{"count":len(rules),"tp":tp,"fp":fp,"tn":tn,"fn":fn,
                 "false_positive_rate":fp/negatives if negatives else None,
                 "recall":tp/positives if positives else None,
                 "gate":bool(negatives and positives and fp*100<=15*negatives and tp*100>=80*positives)}
    }

def load(path):
    data=json.loads(Path(path).read_text(encoding="utf-8"))
    if not isinstance(data,list):
        raise ValueError("expected JSON array")
    return data

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("groups")
    p.add_argument("rules")
    p.add_argument("--provenance",choices=["synthetic","external_unverified"],required=True)
    a=p.parse_args()
    print(json.dumps(evaluate(load(a.groups),load(a.rules),a.provenance),ensure_ascii=False,indent=2))
if __name__=="__main__":
    main()
