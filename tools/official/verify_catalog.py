"""Launch the actual loopback Go service and save deterministic HTTP evidence."""
import argparse
import json
from pathlib import Path
import socket
import subprocess
import tempfile
import time
from urllib.parse import urlencode
from urllib.request import urlopen

ROOT=Path(__file__).resolve().parents[2]
CASES=[
    ("DRG","集合","G43.000",0,1),
    ("DRG","集合","G43.000",1,1),
    ("DRG","DRG","AA19",0,20),
    ("DIP","四、基础规则下的核心病种","A01.0",0,20),
    ("DIP","一、先期分组","37.5100x001",0,20),
    ("DIP","一、先期分组","37.5100x00",0,20),
    ("DIP","一、先期分组","37.5100X001",0,20),
]
EXPECTED=[(2,[1499]),(2,[7564]),(1,[3]),(1,[3]),(1,[5]),(0,[]),(0,[])]

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("json_path");p.add_argument("html_path")
    a=p.parse_args()
    with tempfile.TemporaryDirectory() as tmp:
        binary=Path(tmp)/"catalog"
        subprocess.run(["go","build","-o",str(binary),"./cmd/official-catalog"],cwd=ROOT/"backend",check=True)
        with socket.socket() as s:
            s.bind(("127.0.0.1",0));port=s.getsockname()[1]
        service=subprocess.Popen([str(binary),"-port",str(port)],cwd=ROOT/"backend",stdout=subprocess.DEVNULL)
        base=f"http://127.0.0.1:{port}"
        try:
            for _ in range(100):
                try:
                    with urlopen(base+"/catalog",timeout=1) as r:
                        if r.status==200:break
                except OSError:
                    if service.poll() is not None:raise RuntimeError("catalog stopped")
                    time.sleep(.05)
            else:raise RuntimeError("catalog did not start")
            out=[]
            for (mode,sheet,q,offset,limit),expect in zip(CASES,EXPECTED):
                with urlopen(base+"/api/catalog?"+urlencode(dict(mode=mode,sheet=sheet,q=q,offset=offset,limit=limit))) as r:
                    page=json.load(r)
                assert (page["total"],[row["number"] for row in page["rows"]])==expect
                assert not page["clinicalValidated"] and page["paymentCents"] is None
                out.append({k:page[k] for k in ("mode","sheet","query","offset","total","rows","nextOffset","sourceSha256","clinicalValidated","paymentCents")})
            with urlopen(base+"/catalog?"+urlencode(dict(mode="DRG",sheet="集合",q="G43.000"))) as r:
                html=r.read()
            assert "DI_B00".encode() in html and "7564".encode() in html
            Path(a.json_path).write_text(json.dumps(out,ensure_ascii=False,indent=2)+'\n')
            Path(a.html_path).write_bytes(html)
        finally:
            service.terminate()
            service.wait(timeout=5)
if __name__=="__main__":
    main()
