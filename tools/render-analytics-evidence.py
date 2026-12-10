import json,sys
from PIL import Image,ImageFont,ImageDraw
from fractions import Fraction
data=json.load(open(sys.argv[1]))
im=Image.new("RGB",(1450,700),"#121e2c");d=ImageDraw.Draw(im);F=lambda s:ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",s)
d.text((45,35),"MEDAI / EXACT WEIGHTED ANALYTICS",font=F(37),fill="#e9f4ff")
d.text((45,95),"Actual Go domain output | synthetic DRG facts | v0.9",font=F(24),fill="#95b0ca")
for i,key in enumerate(["","X","Y"]):
 a=data[key];y=157+i*153
 d.rounded_rectangle((40,y,1410,y+138),12,fill="#22364b")
 d.text((62,y+15),("All departments" if key=="" else "Department "+key)+f"   |   {a['Count']} cases / {a['Groups']} groups",font=F(26),fill="#ace7da")
 for j,(label,field) in enumerate([("CMI","CMI"),("Time index","TimeIndex"),("Cost index","CostIndex"),("Cost","Cost")]):
  x=62+j*340;v=a[field];v=str(v) if field=="Cost" or v is None else f"{v}  ({float(Fraction(v)):.3f})"
  d.text((x,y+62),label,font=F(19),fill="#afc3d8");d.text((x,y+87),v,font=F(24),fill="#ffffff")
d.text((45,635),"Exact rational results; synthetic baseline, not real hospital performance or settlement.",font=F(22),fill="#f3d09c")
im.save(sys.argv[2])
