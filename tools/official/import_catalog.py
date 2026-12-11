"""Read corrected national configuration workbooks as raw physical cells.

No clinical interpretation or execution of expressions. Null, strings, numbers,
row positions, and all sheets are retained. Deterministic gzip catalog.
"""
import argparse
import gzip
import json
from pathlib import Path
from import_reference import workbook, DRG_SHA, DIP_SHA

def build(drg_path,dip_path):
    books=[]
    for mode,path,sha in (("DRG",drg_path,DRG_SHA),("DIP",dip_path,DIP_SHA)):
        w=workbook(path,sha)
        try:
            sheets=[]
            for s in w:
                rows=[]
                for i,cells in enumerate(s.values,1):
                    if any(not (v is None or v=="") for v in cells):
                        rows.append({"number":i,"cells":cells})
                sheets.append({"name":s.title,"physicalRows":s.max_row,
                               "maxColumn":s.max_column,"nonemptyRows":len(rows),"rows":rows})
            books.append({"mode":mode,"sha256":sha,"sheets":sheets})
        finally:
            w.close()
    return {"version":"NHSA-3.0-corrected-2026-09-12-catalog",
            "workbooks":books}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("drg");p.add_argument("dip");p.add_argument("output")
    a=p.parse_args()
    data=json.dumps(build(a.drg,a.dip),ensure_ascii=False,separators=(",",":"),allow_nan=False).encode()
    Path(a.output).write_bytes(gzip.compress(data,compresslevel=9,mtime=0))
if __name__=="__main__":
    main()
