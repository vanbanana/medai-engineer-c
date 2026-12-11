"""Execute independently frozen course examples with actual Go binaries."""
import json
import subprocess
import sys
import tempfile
from pathlib import Path
from evaluate import evaluate

ROOT=Path(__file__).resolve().parents[2]
FIXTURES=ROOT/"tools/qa/fixtures"

def read(name):
    return json.loads((FIXTURES/name).read_text())

def run(binary,args=(),data=None):
    result=subprocess.run([str(binary),*args],cwd=ROOT/"backend",input=data,
                          text=True,check=True,capture_output=True)
    return json.loads(result.stdout)

def build(path,package):
    subprocess.run(["go","build","-o",str(path),package],cwd=ROOT/"backend",check=True)

def main():
    with tempfile.TemporaryDirectory() as tmp:
        ref=Path(tmp)/"reference"
        audit=Path(tmp)/"audit"
        build(ref,"./cmd/official-reference")
        build(audit,"./cmd/qa-audit")
        group=[]
        for row in read("official-reference-labels.json"):
            r=run(ref,["-mode",row["mode"],"-operation",row["operation"]])
            observed=(r.get("drgCode") or f"{r.get('category')}/{r.get('serial')}") if r["status"]=="REFERENCE_MATCH" else "REVIEW_REQUIRED"
            if r["clinicalValidated"] or any(r[k] is not None for k in ("weightMilli","points","paymentCents")):
                raise ValueError("unsupported clinical or monetary result")
            if not r["evidence"] or r["evidence"][-1]["row"]!=row["sourceRow"]:
                raise ValueError("source-row mismatch")
            group.append({"id":row["id"],"expected":row["expected"],"observed":observed,
                          "reason":"" if observed==row["expected"] else "national_reference_mismatch"})
        for mode,op in (("DRG",""),("DRG","50.5100X002"),("DRG","55.6100"),("DIP","39.6500"),("DIP","33.5000")):
            r=run(ref,["-mode",mode,"-operation",op])
            if r["status"]!="REVIEW_REQUIRED" or r.get("drgCode") or r.get("serial"):
                raise ValueError("unsafe default")
        inputs=read("synthetic-cases.json")
        labels=read("synthetic-labels-independent.json")
        observed=run(audit,data=json.dumps(inputs))
        expected={r["id"]:r["expectedHits"] for r in labels}
        if len(expected)!=len(labels) or len(observed)!=len(inputs) or set(expected)!={r["id"] for r in observed} or len({r["id"] for r in observed})!=len(observed):
            raise ValueError("incomplete or duplicate case set")
        rule_ids={f"DEMO-{i:03d}" for i in range(1,31)}
        pairs=[]
        for r in observed:
            if not r["synthetic"] or not set(r["observedHits"])<=rule_ids or not set(expected[r["id"]])<=rule_ids:
                raise ValueError("invalid rule ID or provenance")
            for rule in sorted(rule_ids):
                pairs.append({"id":f'{r["id"]}/{rule}',
                              "expected":rule in expected[r["id"]],"observed":rule in r["observedHits"]})
        summary=evaluate(group,pairs,"synthetic")
        out={"scope":"COURSE_ALTERNATIVE_ONLY","formalAcceptance":"UNVERIFIED",
             "nationalConfiguration":{"count":summary["group"]["count"],"matched":summary["group"]["matched"],"mismatches":summary["group"]["mismatches"],"cases":group},
             "syntheticRules":summary["rules"],"caseCount":len(observed),
             "cases":[{"id":r["id"],"expectedHits":expected[r["id"]],**r} for r in observed],
             "clinicalGroupAgreement":None,"clinicalFPR":None,"clinicalRecall":None}
        print(json.dumps(out,ensure_ascii=False,indent=2))
        if summary["group"]["matched"]!=15 or len(pairs)!=300 or not summary["rules"]["gate"] or summary["rules"]["tp"]!=25 or summary["rules"]["tn"]!=275 or summary["rules"]["fp"] or summary["rules"]["fn"]:
            return 1
    return 0
if __name__=="__main__":
    sys.exit(main())
