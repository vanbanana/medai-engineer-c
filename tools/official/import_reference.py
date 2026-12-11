"""Extract a bounded, unambiguous national configuration-reference subset.

Dev dependency: openpyxl 3.1.5. No clinical patient records or financial inputs.
Only the leading simple operation-membership rules are compiled. Later rules,
including combination, age and exclusion logic, remain outside this scope.
"""
import argparse
import hashlib
import json
import re
from collections import defaultdict
from pathlib import Path
from zipfile import ZipFile
import openpyxl

DRG_SHA = "aae8c10f7a5bb5317898c5ef763b7beeec1d7f863da286269d4dc4dd186e2e1f"
DIP_SHA = "dec2b17b8f277bec8153d8d8922380e8145ca420dc90758bcb45ad2a98a5dc7d"

def workbook(path, expected_sha):
    if hashlib.sha256(Path(path).read_bytes()).hexdigest() != expected_sha:
        raise ValueError("unexpected official workbook SHA256")
    with ZipFile(path) as z:
        if z.testzip() is not None:
            raise ValueError("invalid XLSX")
    return openpyxl.load_workbook(path, read_only=True, data_only=True)

def evidence(sheet, row, **fields):
    return {"sheet": sheet, "row": row, "fields": fields}

def import_pack(drg_path, dip_path):
    drg, dip = workbook(drg_path, DRG_SHA), workbook(dip_path, DIP_SHA)
    try:
        metadata = {"DRG": {s.title:s.max_row for s in drg},
                    "DIP": {s.title:s.max_row for s in dip}}
        mdc_row = next(drg["MDC"].iter_rows(min_row=3,max_row=3,values_only=True))
        if mdc_row != ("MDCA","先期分组",None,1):
            raise ValueError("unexpected first MDC")
        groups = defaultdict(list)
        for rn, r in enumerate(drg["DRG"].iter_rows(min_row=2,values_only=True),2):
            groups[r[3]].append((rn,r))
        sets = defaultdict(list)
        for rn, r in enumerate(drg["集合"].iter_rows(min_row=2,values_only=True),2):
            if isinstance(r[0],str) and r[3]=="OP":
                sets[r[0]].append((rn,r[1]))
        drg_rows = []
        # Stop *before* the first complex branch, never skip it and match later.
        for rn,r in enumerate(drg["ADRG"].iter_rows(min_row=3,values_only=True),3):
            code,name,rule,mdc,order,*_ = r
            if mdc!="MDCA":
                break
            match = re.fullmatch(r"ZYSS in (OP_[A-Z0-9]+)",rule or "")
            if not match or order!=len(drg_rows)+1:
                break
            members=sets[match[1]]
            sub=groups[code]
            if not members or len(sub)!=1:
                break
            sr,s=sub[0]
            if s[2] is not None or s[3]!=code or s[4]!=mdc or s[5]!=1:
                break
            drg_rows.append({"mdc":mdc,"adrg":code,"drgCode":s[0],"name":name,
                             "operations":[member[1] for member in members],
                             "evidence":[evidence("MDC",3,code=mdc,order="1"),
                                         evidence("ADRG",rn,code=code,rule=rule),
                                         *[evidence("集合",i,set=match[1],operation=op) for i,op in members],
                                         evidence("DRG",sr,code=s[0],adrg=code)]})
        dip_rows=[]
        sheet="一、先期分组"
        for rn,r in enumerate(dip[sheet].iter_rows(min_row=4,values_only=True),4):
            cat,serial,name,dx,_,ops,_,note=r
            if cat!="XQ" or serial!=len(dip_rows)+1 or dx!="所有诊断" or note or not isinstance(ops,str):
                break
            operation_list=ops.split("|")
            if not all(re.fullmatch(r"[0-9]{2}\.[0-9x]+",o) for o in operation_list):
                break
            dip_rows.append({"category":cat,"serial":serial,"name":name,
                             "operations":operation_list,
                             "evidence":[evidence(sheet,rn,category=cat,serial=str(serial),diagnosis=dx,operation=ops)]})
        if len(drg_rows)!=5 or len(dip_rows)!=10:
            raise ValueError("unexpected bounded reference scope")
        return {"version":"NHSA-3.0-corrected-2026-09-12-reference-prefix",
                "sourceDrg":DRG_SHA,"sourceDip":DIP_SHA,"clinicalValidated":False,
                "workbookPhysicalRows":metadata,"drg":drg_rows,"dip":dip_rows}
    finally:
        drg.close()
        dip.close()

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("drg");p.add_argument("dip")
    args=p.parse_args()
    print(json.dumps(import_pack(args.drg,args.dip),ensure_ascii=False,indent=2))
if __name__=="__main__":
    main()
