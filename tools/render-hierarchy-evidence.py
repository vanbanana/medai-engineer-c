"""Render actual HTTP output, no hardcoded match/payment results."""
import sys,json
from PIL import Image,ImageDraw,ImageFont
responses=[json.load(open(p)) for p in sys.argv[1:3]]
im=Image.new("RGB",(1500,830),"#101b29");d=ImageDraw.Draw(im)
font="/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
F=lambda n:ImageFont.truetype(font,n)
d.text((56,40),"MEDAI / GROUPING DIAGNOSTICS",font=F(38),fill="#e9f2ff")
d.text((57,100),"Actual local HTTP responses  |  Synthetic reference rules  |  v0.8",font=F(24),fill="#95aec9")
for idx,resp in enumerate(responses):
 r=resp["data"];assert resp["code"]==0 and r["synthetic"]
 y=165+idx*315
 d.rounded_rectangle((50,y,1450,y+290),14,fill="#213246")
 d.text((80,y+22),f"{'DRG' if idx==0 else 'DIP'}   /   {r['code']}   /   {r['status']}",font=F(29),fill="#b3e9d5")
 d.text((80,y+65),f"Version: {r['version']}   |   Trace: {resp['traceId']}",font=F(20),fill="#a9bdd3")
 steps=r["path"];width=1280//len(steps)
 for i,s in enumerate(steps):
  x=80+i*width
  d.rounded_rectangle((x,y+110,x+width-10,y+192),8,fill="#344c65")
  d.text((x+10,y+120),s["stage"],font=F(19),fill="#a9bdd3")
  d.text((x+10,y+150),s["result"],font=F(19),fill="#ffffff")
 d.text((80,y+220),f"Estimated demo payment (cents): {r['estimatedPaymentCents']}   |    Cost difference (cents): {r['profitCents']}",font=F(23),fill="#f1d6a1")
d.text((57,790),"Synthetic demonstration only. Not official grouping, clinical guidance, or reimbursement.",font=F(21),fill="#f3b97c")
im.save(sys.argv[3])
