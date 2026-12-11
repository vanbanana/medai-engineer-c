"""Run the actual loopback reference service against frozen source examples."""
import json
from pathlib import Path
import socket
import subprocess
import tempfile
import time
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import urlopen

ROOT=Path(__file__).resolve().parents[2]
FZ=("FUZHOU","DRG-2.0-2025","DRG")
EZ=("EZHOU","DIP-2026")
CASES=[
 (*FZ,"0000","2025-06-07",200,"0.2084","WEIGHT",1),
 (*FZ,"AA19","2025-06-07",200,None,"ACTUAL_COST",2),
 (*FZ,"TR19","2025-06-07",200,None,"PER_DAY",758),
 (*FZ,"IB13","2025-06-07",200,"4.4266","WEIGHT",408),
 (*FZ,"ZZ15","2025-06-07",200,"0.7934","WEIGHT",839),
 (*EZ,"CORE","A02.0","2026-11-19",200,"579.31","BASE_POINTS",4),
 (*EZ,"COMPREHENSIVE","A-BSZL","2026-11-19",200,"715.08","BASE_POINTS",4),
 (*EZ,"BASIC","K12.1","2026-11-19",200,"211.113","BASIC_POINTS",4),
 (*EZ,"CORE","A-BSZL","2026-11-19",404,None,None,None),
 (*EZ,"CORE","A02.0","2026-11-18",404,None,None,None),
 (*FZ,"AA19","2025-06-06",404,None,None,None),
 ("FUZHOU","NHSA-3.0","DRG","AA19","2026-12-01",404,None,None,None),
 ("EZHOU","DRG-2.0-2025","DRG","AA19","2026-12-01",404,None,None,None),
 (*FZ,"aa19","2025-06-07",404,None,None,None),
]
def main():
    with tempfile.TemporaryDirectory() as tmp:
        binary=Path(tmp)/"regional"
        subprocess.run(["go","build","-o",str(binary),"./cmd/regional-reference"],cwd=ROOT/"backend",check=True)
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0));port=sock.getsockname()[1]
        svc=subprocess.Popen([str(binary),"-port",str(port)],cwd=ROOT/"backend")
        base=f"http://127.0.0.1:{port}/api/regional"
        try:
            for _ in range(100):
                try:
                    urlopen(base,timeout=1)
                except HTTPError as e:
                    if e.code==400:break
                except OSError:
                    if svc.poll() is not None:raise RuntimeError("service stopped")
                    time.sleep(.05)
            else:raise RuntimeError("service not ready")
            out=[]
            for region,version,kind,code,known,status,value,measure,ordinal in CASES:
                q=dict(region=region,version=version,kind=kind,code=code,knownOn=known)
                try:
                    with urlopen(base+"?"+urlencode(q)) as r: actual=r.status;response=json.load(r)
                except HTTPError as e:actual=e.code;response=json.load(e)
                assert actual==status and response["paymentCents"] is None and not response["clinicalValidated"]
                row=response["row"]
                if status==200:
                    assert (row["value"],row["measure"],row["ordinal"])==(value,measure,ordinal)
                else:assert row is None
                out.append(dict(request=q,status=actual,response=response))
            print(json.dumps(out,ensure_ascii=False,indent=2))
        finally:
            svc.terminate();svc.wait(timeout=5)
if __name__=="__main__":main()
