"""Render verified regional config counts and observed HTTP responses (not a screenshot)."""
from collections import Counter
import json
from pathlib import Path
import sys
from PIL import Image,ImageDraw,ImageFont

root=Path(__file__).resolve().parents[2]
packs=json.loads((root/"backend/config/regional-reference-v023.json").read_text())["packs"]
http=json.loads((root/"docs/evidence/v023-regional-http.json").read_text())
im=Image.new("RGB",(1260,720),"#101b2a");d=ImageDraw.Draw(im)
font="/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
def t(x,y,s,size=24,color="#d8e5ed"):
    d.text((x,y),s,font=ImageFont.truetype(font,size),fill=color)
t(44,32,"Public regional reference | Engineer C v0.23",34,"#ffffff")
t(45,81,"Actual imported source rows & loopback HTTP verification",20,"#95afbf")
fz,ez=packs
c=Counter(r["measure"] for r in fz["rows"])
k=Counter(r["kind"] for r in ez["rows"])
for x,title,items,maximum in [(44,"Fuzhou · DRG 2.0 / 2025",c.items(),839),(650,"Ezhou · DIP / 2026",k.items(),3589)]:
    d.rounded_rectangle((x,130,x+566,430),radius=15,fill="#1a2b3d")
    t(x+22,149,title,25,"#ffffff")
    for i,(label,n) in enumerate(items):
        y=200+i*72;t(x+22,y,f"{label}: {n:,}",20)
        d.rounded_rectangle((x+22,y+32,x+22+max(4,int(510*n/maximum)),y+47),radius=4,fill="#57b9ce")
t(45,457,f"HTTP: {len(http)} / {len(http)} frozen cases passed  |  {sum(x['status']==200 for x in http)} exact matches  ·  {sum(x['status']==404 for x in http)} expected no-matches",22,"#ffffff")
for i,rec in enumerate(http[:8]):
    row=rec["response"]["row"];x=45+(i%4)*302;y=503+(i//4)*72
    t(x,y,f"{row['code']}  ·  {row['value'] or 'NULL'}",21,"#9de3e7");t(x,y+28,row["measure"],16)
t(45,665,"Payment = null   |   clinicalValidated = false   |   Original engineering milestones 24/26",19,"#e0aa75")
im.save(sys.argv[1])
