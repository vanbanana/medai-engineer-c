"""Compile public regional preassigned-group reference measures; no grouping or settlement."""
import argparse
from collections import Counter
from decimal import Decimal
from hashlib import sha256
import json
from pathlib import Path
import re
import subprocess
import openpyxl

FZ_SHA = "19fea123d84ca3d28bcb7babc31aeba6f769665c165b64b1d64c882a6575fe4b"
EZ_SHA = "ad4f0de10fdf78050bad984cc97fea68acdd4ce02778d35c0536d8c367d72a38"
FZ_URL = "https://ybj.fuzhou.gov.cn/zwgk/zfxxgk/gkml/zcwj/202506/P020250606617132773054.pdf"
EZ_URL = "https://ybj.ezhou.gov.cn/xwzx/tzgg/202611/P020261119339686914834.xlsx"

def checked(path, expected):
    if sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError(f"source SHA mismatch: {path}")

def fuzhou(path):
    checked(path, FZ_SHA)
    pages = subprocess.check_output(["pdftotext", "-layout", str(path), "-"], text=True).split("\f")
    rows = []
    for page, text in enumerate(pages, 1):
        for line in text.splitlines():
            m = re.fullmatch(r"\s*(\d+)\s+([A-Z0-9]{3,4})\s+.*?\s*(\d+\.\d{4}|据实支付|按床日付费)(?:\s+(疑难病组|基层病组))?\s*", line)
            if not m:
                continue
            seq, code, raw, mark = m.groups()
            mode = {"据实支付": "ACTUAL_COST", "按床日付费": "PER_DAY"}.get(raw, "WEIGHT")
            rows.append(dict(kind="DRG", code=code, ordinal=int(seq), page=page, sheet=None,
                             measure=mode, value=raw if mode=="WEIGHT" else None,
                             category={"疑难病组":"DIFFICULT","基层病组":"BASIC",None:"REGULAR"}[mark]))
    if [r["ordinal"] for r in rows] != list(range(1,840)) or len({r["code"] for r in rows}) != 839:
        raise ValueError("Fuzhou sequence/key mismatch")
    if Counter(r["measure"] for r in rows) != {"WEIGHT":774,"ACTUAL_COST":50,"PER_DAY":15} or Counter(r["category"] for r in rows) != {"REGULAR":739,"BASIC":65,"DIFFICULT":35}:
        raise ValueError("Fuzhou mode/category mismatch")
    return dict(region="FUZHOU",version="DRG-2.0-2025",effective="2025-01-01",published="2025-06-06",issued="2025-05-16",sha256=FZ_SHA,url=FZ_URL,rows=rows)

def ezhou(path):
    checked(path,EZ_SHA)
    w = openpyxl.load_workbook(path, read_only=True, data_only=True)
    rows=[]
    for kind, title, count, pointcol, mode in [
        ("CORE","核心病种2463组",2463,10,"BASE_POINTS"),
        ("COMPREHENSIVE","综合病种1066组",1066,10,"BASE_POINTS"),
        ("BASIC","基层病种",60,3,"BASIC_POINTS")]:
        selected=[]
        for rowno, cells in enumerate(w[title].values,1):
            if rowno<=3:continue
            if not isinstance(cells[0],int) or not isinstance(cells[1],str):
                raise ValueError(f"invalid row {title}:{rowno}")
            points=Decimal(str(cells[pointcol]))
            if not points.is_finite() or points<=0:raise ValueError("invalid points")
            value=format(points,"f")
            selected.append(dict(kind=kind,code=cells[1],ordinal=rowno,page=None,sheet=title,
                                 measure=mode,value=value,category=kind))
        if len(selected)!=count or len({r["code"] for r in selected})!=count:raise ValueError("Ezhou row/key mismatch")
        rows.extend(selected)
    if len({r["code"] for r in rows if r["kind"]!="BASIC"})!=3529:raise ValueError("core/comprehensive overlap")
    w.close()
    return dict(region="EZHOU",version="DIP-2026",effective="2026-01-01",published="2026-11-18",issued="2026-11-18",sha256=EZ_SHA,url=EZ_URL,rows=rows)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("fuzhou",type=Path);p.add_argument("ezhou",type=Path);p.add_argument("output",type=Path);a=p.parse_args()
    obj={"packs":[fuzhou(a.fuzhou),ezhou(a.ezhou)]}
    a.output.write_text(json.dumps(obj, ensure_ascii=False,separators=(",",":"))+"\n")
    print({p["region"]:len(p["rows"]) for p in obj["packs"]})
if __name__=="__main__":main()
